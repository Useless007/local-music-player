package services

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

// YTDLPService handles YouTube metadata fetching
type YTDLPService struct {
	Executable string
}

// NewYTDLPService creates a new YTDLP service
func NewYTDLPService() *YTDLPService {
	return &YTDLPService{
		Executable: "yt-dlp", // Assume in PATH, or use full path if needed
	}
}

// VideoInfo represents the metadata from yt-dlp
type VideoInfo struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Duration    int    `json:"duration"`
	Thumbnail   string `json:"thumbnail"`
	URL         string `json:"webpage_url"`
	Description string `json:"description"`
	Uploader    string `json:"uploader"`
}

// FetchMetadata fetches video metadata using yt-dlp
func (y *YTDLPService) FetchMetadata(url string) (*VideoInfo, error) {
	// Validate URL is YouTube
	if !y.isYouTubeURL(url) {
		return nil, fmt.Errorf("invalid YouTube URL")
	}

	// Run yt-dlp --dump-json
	cmd := exec.Command(y.Executable, "--dump-json", url)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to execute yt-dlp: %w", err)
	}

	// Parse JSON
	var info VideoInfo
	if err := json.Unmarshal(output, &info); err != nil {
		return nil, fmt.Errorf("failed to parse yt-dlp output: %w", err)
	}

	return &info, nil
}

// GetStreamURL gets the best audio stream URL
func (y *YTDLPService) GetStreamURL(url string) (string, error) {
	if !y.isYouTubeURL(url) {
		return "", fmt.Errorf("invalid YouTube URL")
	}

	cmd := exec.Command(y.Executable, "-f", "bestaudio", "--get-url", url)
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get stream URL: %w", err)
	}

	streamURL := strings.TrimSpace(string(output))
	if streamURL == "" {
		return "", fmt.Errorf("empty stream URL")
	}

	return streamURL, nil
}

// isYouTubeURL checks if the URL is a valid YouTube URL
func (y *YTDLPService) isYouTubeURL(url string) bool {
	youtubeRegex := regexp.MustCompile(`^(https?://)?(www\.)?(youtube\.com/watch\?v=|youtu\.be/|youtube\.com/embed/|youtube\.com/v/)[a-zA-Z0-9_-]{11}`)
	return youtubeRegex.MatchString(url)
}

// ExtractVideoID extracts the YouTube video ID from URL
func (y *YTDLPService) ExtractVideoID(url string) (string, error) {
	if !y.isYouTubeURL(url) {
		return "", fmt.Errorf("invalid YouTube URL")
	}

	// Simple extraction - in production, use a proper parser
	if strings.Contains(url, "youtu.be/") {
		parts := strings.Split(url, "youtu.be/")
		if len(parts) > 1 {
			return strings.Split(parts[1], "?")[0], nil
		}
	} else if strings.Contains(url, "watch?v=") {
		parts := strings.Split(url, "watch?v=")
		if len(parts) > 1 {
			return strings.Split(parts[1], "&")[0], nil
		}
	}

	return "", fmt.Errorf("could not extract video ID")
}