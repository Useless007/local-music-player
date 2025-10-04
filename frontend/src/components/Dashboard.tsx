"use client";

import { useState, useEffect, useRef, useCallback } from "react";
import Image from "next/image";
import { QueueResponse, Track } from "../types";

interface WSMessage {
  type: "queue_update" | "status_update" | "error";
  data: Record<string, unknown>;
}

export default function Dashboard() {
  const [queue, setQueue] = useState<QueueResponse>({
    playing: null,
    queue: [],
  });
  const [newUrl, setNewUrl] = useState("");
  const [loading, setLoading] = useState(false);
  const wsRef = useRef<WebSocket | null>(null);

  // WebSocket connection
  const connectWebSocket = useCallback(() => {
    const ws = new WebSocket(`ws://${window.location.host}/ws`);
    wsRef.current = ws;

    ws.onopen = () => {
      console.log("WebSocket connected");
    };

    ws.onmessage = (event) => {
      try {
        const message: WSMessage = JSON.parse(event.data);
        handleWSMessage(message);
      } catch (error) {
        console.error("Failed to parse WebSocket message:", error);
      }
    };

    ws.onclose = () => {
      console.log("WebSocket disconnected");
      // Reconnect after delay
      setTimeout(connectWebSocket, 3000);
    };

    ws.onerror = (error) => {
      console.error("WebSocket error:", error);
    };
  }, []);

  const handleWSMessage = (message: WSMessage) => {
    switch (message.type) {
      case "queue_update":
        // Coerce incoming data to the expected QueueResponse shape to avoid
        // runtime errors when fields are missing or null (e.g. queue === null).
        try {
          const raw = message.data as unknown;
          if (raw && typeof raw === "object") {
            const r = raw as Record<string, unknown>;

            const asString = (v: unknown) => (typeof v === "string" ? v : "");
            const asNumber = (v: unknown) =>
              typeof v === "number"
                ? v
                : typeof v === "string" && !isNaN(Number(v))
                ? Number(v)
                : 0;
            const asStatus = (v: unknown): Track["status"] =>
              v === "queued" ||
              v === "playing" ||
              v === "played" ||
              v === "error"
                ? (v as Track["status"])
                : "queued";

            const normalizeTrack = (obj: unknown): Track | null => {
              if (!obj || typeof obj !== "object") return null;
              const o = obj as Record<string, unknown>;
              const title = asString(o.title);
              if (!title) return null;
              return {
                id: asNumber(o.id),
                url: asString(o.url),
                title,
                duration: asNumber(o.duration),
                thumbnail: asString(o.thumbnail),
                status: asStatus(o.status),
                added_by: asString(o.added_by || o.requested_by),
                added_at: asString(o.added_at),
                started_at:
                  typeof o.started_at === "string" ? o.started_at : undefined,
                finished_at:
                  typeof o.finished_at === "string" ? o.finished_at : undefined,
                error_message:
                  typeof o.error_message === "string"
                    ? o.error_message
                    : typeof o.error_msg === "string"
                    ? o.error_msg
                    : undefined,
              };
            };

            const playingRaw = r.playing;
            const playing = normalizeTrack(playingRaw);

            const qList: Track[] = Array.isArray(r.queue)
              ? (r.queue as unknown[])
                  .map(normalizeTrack)
                  .filter((t): t is Track => t !== null)
              : [];

            setQueue({ playing: playing ?? null, queue: qList });
          } else {
            console.warn("queue_update received with unexpected payload", raw);
            setQueue({ playing: null, queue: [] });
          }
        } catch (e) {
          console.error("Malformed queue_update message", e, message.data);
        }
        break;
      case "status_update":
        // On status updates, we can refresh the queue periodically/minimally
        // or trust the payload if it includes playing details. For simplicity,
        // trigger a fetch to keep UI in sync.
        fetchQueue();
        break;
      case "error":
        console.error(
          "WebSocket error:",
          (message.data as unknown as { message: string }).message
        );
        break;
      default:
        console.log("Unknown message type:", message.type);
    }
  };

  // Fetch queue data
  const fetchQueue = async () => {
    try {
      const response = await fetch("/api/queue");
      if (response.ok) {
        const data = (await response.json()) as unknown;
        if (data && typeof data === "object") {
          const d = data as Record<string, unknown>;

          const asString = (v: unknown) => (typeof v === "string" ? v : "");
          const asNumber = (v: unknown) =>
            typeof v === "number"
              ? v
              : typeof v === "string" && !isNaN(Number(v))
              ? Number(v)
              : 0;
          const asStatus = (v: unknown): Track["status"] =>
            v === "queued" || v === "playing" || v === "played" || v === "error"
              ? (v as Track["status"])
              : "queued";

          const normalizeTrack = (obj: unknown): Track | null => {
            if (!obj || typeof obj !== "object") return null;
            const o = obj as Record<string, unknown>;
            const title = asString(o.title);
            if (!title) return null;
            return {
              id: asNumber(o.id),
              url: asString(o.url),
              title,
              duration: asNumber(o.duration),
              thumbnail: asString(o.thumbnail),
              status: asStatus(o.status),
              added_by: asString(o.added_by || o.requested_by),
              added_at: asString(o.added_at),
              started_at:
                typeof o.started_at === "string" ? o.started_at : undefined,
              finished_at:
                typeof o.finished_at === "string" ? o.finished_at : undefined,
              error_message:
                typeof o.error_message === "string"
                  ? o.error_message
                  : typeof o.error_msg === "string"
                  ? o.error_msg
                  : undefined,
            };
          };

          const playing = normalizeTrack(d.playing);
          const qList: Track[] = Array.isArray(d.queue)
            ? (d.queue as unknown[])
                .map(normalizeTrack)
                .filter((t): t is Track => t !== null)
            : [];
          setQueue({ playing: playing ?? null, queue: qList });
        } else {
          setQueue({ playing: null, queue: [] });
        }
      }
    } catch (error) {
      console.error("Failed to fetch queue:", error);
    }
  };

  // Add track to queue
  const addTrack = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!newUrl.trim()) return;

    setLoading(true);
    try {
      const response = await fetch("/api/queue", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ url: newUrl }),
      });

      if (response.ok) {
        setNewUrl("");
        // WebSocket will update the queue
      } else {
        const error = await response.json();
        alert(`Error: ${error.error}`);
      }
    } catch (error) {
      console.error("Failed to add track:", error);
      alert("Failed to add track");
    } finally {
      setLoading(false);
    }
  };

  // Control playback
  const controlPlayback = async (action: "play" | "pause" | "skip") => {
    try {
      const response = await fetch(`/api/control/${action}`, {
        method: "POST",
      });
      if (!response.ok) {
        console.error(`Failed to ${action}`);
      }
      // WebSocket will update the UI
    } catch (error) {
      console.error(`Failed to ${action}:`, error);
    }
  };

  // Delete track
  const deleteTrack = async (id: number) => {
    try {
      const response = await fetch(`/api/queue/${id}`, { method: "DELETE" });
      if (!response.ok) {
        console.error("Failed to delete track");
      }
      // WebSocket will update the UI
    } catch (error) {
      console.error("Failed to delete track:", error);
    }
  };

  // Initial load and WebSocket connection
  useEffect(() => {
    // Initial data fetch
    fetchQueue();

    // Connect WebSocket
    connectWebSocket();

    // Cleanup
    return () => {
      if (wsRef.current) {
        wsRef.current.close();
      }
    };
  }, [connectWebSocket]);

  return (
    <div className="min-h-screen bg-gray-100 p-4">
      <div className="max-w-4xl mx-auto">
        <h1 className="text-3xl font-bold mb-8 text-center">
          LAN Music Player
        </h1>

        {/* Add Track Form */}
        <div className="bg-white rounded-lg shadow-md p-6 mb-6">
          <h2 className="text-xl font-semibold mb-4">Add YouTube Video</h2>
          <form onSubmit={addTrack} className="flex gap-2">
            <input
              type="url"
              value={newUrl}
              onChange={(e) => setNewUrl(e.target.value)}
              placeholder="Paste YouTube URL here..."
              className="flex-1 px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              required
            />
            <button
              type="submit"
              disabled={loading}
              className="px-6 py-2 bg-blue-500 text-white rounded-lg hover:bg-blue-600 disabled:opacity-50"
            >
              {loading ? "Adding..." : "Add to Queue"}
            </button>
          </form>
        </div>

        {/* Now Playing */}
        {queue.playing && (
          <div className="bg-white rounded-lg shadow-md p-6 mb-6">
            <h2 className="text-xl font-semibold mb-4">Now Playing</h2>
            <div className="flex items-center gap-4">
              <Image
                src={queue.playing.thumbnail}
                alt={queue.playing.title}
                width={64}
                height={64}
                className="w-16 h-16 rounded"
              />
              <div className="flex-1">
                <h3 className="font-medium">{queue.playing.title}</h3>
                <p className="text-sm text-gray-600">
                  Added by {queue.playing.added_by}
                </p>
              </div>
            </div>
          </div>
        )}

        {/* Controls */}
        <div className="bg-white rounded-lg shadow-md p-6 mb-6">
          <h2 className="text-xl font-semibold mb-4">Controls</h2>
          <div className="flex gap-2">
            <button
              onClick={() => controlPlayback("play")}
              className="px-4 py-2 bg-green-500 text-white rounded hover:bg-green-600"
            >
              Play
            </button>
            <button
              onClick={() => controlPlayback("pause")}
              className="px-4 py-2 bg-yellow-500 text-white rounded hover:bg-yellow-600"
            >
              Pause
            </button>
            <button
              onClick={() => controlPlayback("skip")}
              className="px-4 py-2 bg-red-500 text-white rounded hover:bg-red-600"
            >
              Skip
            </button>
          </div>
        </div>

        {/* Queue */}
        <div className="bg-white rounded-lg shadow-md p-6">
          <h2 className="text-xl font-semibold mb-4">
            Queue ({queue?.queue?.length ?? 0} tracks)
          </h2>
          {(queue?.queue?.length ?? 0) === 0 ? (
            <p className="text-gray-500">No tracks in queue</p>
          ) : (
            <div className="space-y-2">
              {(queue?.queue ?? []).map((track) => (
                <div
                  key={track.id}
                  className="flex items-center gap-4 p-3 border border-gray-200 rounded"
                >
                  <Image
                    src={track.thumbnail}
                    alt={track.title}
                    width={48}
                    height={48}
                    className="w-12 h-12 rounded"
                  />
                  <div className="flex-1">
                    <h3 className="font-medium">{track.title}</h3>
                    <p className="text-sm text-gray-600">
                      {track.duration}s • Added by {track.added_by}
                    </p>
                  </div>
                  <span
                    className={`px-2 py-1 text-xs rounded ${
                      track.status === "queued"
                        ? "bg-gray-200 text-gray-800"
                        : track.status === "playing"
                        ? "bg-green-200 text-green-800"
                        : track.status === "played"
                        ? "bg-blue-200 text-blue-800"
                        : "bg-red-200 text-red-800"
                    }`}
                  >
                    {track.status}
                  </span>
                  <button
                    onClick={() => deleteTrack(track.id)}
                    className="px-3 py-1 text-red-600 hover:bg-red-50 rounded"
                  >
                    Remove
                  </button>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
