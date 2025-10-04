// types.ts
export interface Track {
  id: number;
  url: string;
  title: string;
  duration: number;
  thumbnail: string;
  status: "queued" | "playing" | "played" | "removed" | "error";
  added_by: string;
  added_at: string;
  started_at?: string;
  finished_at?: string;
  error_message?: string;
}

export interface QueueResponse {
  playing: Track | null;
  queue: Track[];
}

export interface StatusResponse {
  playing: {
    id: number;
    title: string;
  } | null;
  queue_length: number;
}
