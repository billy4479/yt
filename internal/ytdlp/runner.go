package ytdlp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

type Runner struct {
	YtdlpBin  string
	FfmpegBin string
}

func NewRunner() *Runner {
	return &Runner{
		YtdlpBin:  "yt-dlp",
		FfmpegBin: "ffmpeg",
	}
}

// Inspect fetches video or playlist metadata using yt-dlp -J without touching disk.
func (r *Runner) Inspect(ctx context.Context, rawURL string) (*InfoResponse, error) {
	if err := ValidateURL(rawURL); err != nil {
		return nil, err
	}

	cmd := exec.CommandContext(
		ctx,
		r.YtdlpBin,
		"-J",
		"--flat-playlist",
		"--no-warnings",
		"--",
		rawURL,
	)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("yt-dlp failed: %s", msg)
	}

	var raw RawInfo
	if err := json.Unmarshal(stdout.Bytes(), &raw); err != nil {
		return nil, fmt.Errorf("failed to parse yt-dlp output: %w", err)
	}

	uploader := raw.Uploader
	if uploader == "" {
		uploader = raw.Channel
	}
	pageURL := raw.WebpageURL
	if pageURL == "" {
		pageURL = rawURL
	}

	if raw.Type == "playlist" || len(raw.Entries) > 0 {
		entries := make([]PlaylistEntry, 0, len(raw.Entries))
		for _, e := range raw.Entries {
			entryURL := e.WebpageURL
			if entryURL == "" {
				entryURL = e.URL
			}
			if entryURL == "" {
				continue
			}
			thumb := e.Thumbnail
			if thumb == "" && len(e.Thumbnails) > 0 {
				thumb = e.Thumbnails[len(e.Thumbnails)-1].URL
			}
			title := e.Title
			if title == "" {
				title = e.ID
			}
			entries = append(entries, PlaylistEntry{
				ID:        e.ID,
				Title:     title,
				URL:       entryURL,
				Duration:  e.Duration,
				Thumbnail: thumb,
			})
		}

		return &InfoResponse{
			Type:      "playlist",
			ID:        raw.ID,
			Title:     raw.Title,
			Uploader:  uploader,
			Thumbnail: raw.Thumbnail,
			URL:       pageURL,
			Entries:   entries,
		}, nil
	}

	return &InfoResponse{
		Type:      "video",
		ID:        raw.ID,
		Title:     raw.Title,
		Uploader:  uploader,
		Duration:  raw.Duration,
		Thumbnail: raw.Thumbnail,
		URL:       pageURL,
		Formats:   SelectFormats(raw.Formats),
	}, nil
}

// StreamFormat pipes a single yt-dlp format directly to w.
// It runs yt-dlp in an isolated temporary directory so segmented formats
// (e.g. HLS/DASH) can write transient fragment files even on a read-only
// root filesystem and without colliding across concurrent requests.
func (r *Runner) StreamFormat(ctx context.Context, rawURL, formatID string, w io.Writer) error {
	if err := ValidateURL(rawURL); err != nil {
		return err
	}
	if err := ValidateFormatID(formatID); err != nil {
		return err
	}

	tmpDir, err := os.MkdirTemp("", "yt-dlp-*")
	if err != nil {
		return fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	cmd := exec.CommandContext(
		ctx,
		r.YtdlpBin,
		"-f", formatID,
		"-o", "-",
		"--no-part",
		"--no-warnings",
		"--",
		rawURL,
	)
	cmd.Dir = tmpDir

	var stderr cappedBuffer
	cmd.Stdout = w
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("stream failed: %s", msg)
	}
	return nil
}

// StreamAudioMP3 pipes yt-dlp bestaudio directly into ffmpeg and streams MP3 to w.
func (r *Runner) StreamAudioMP3(ctx context.Context, rawURL string, w io.Writer) error {
	if err := ValidateURL(rawURL); err != nil {
		return err
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	tmpDir, err := os.MkdirTemp("", "yt-dlp-*")
	if err != nil {
		return fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	ytCmd := exec.CommandContext(
		ctx,
		r.YtdlpBin,
		"-f", "bestaudio/best",
		"-o", "-",
		"--no-part",
		"--no-warnings",
		"--",
		rawURL,
	)
	ytCmd.Dir = tmpDir

	ffCmd := exec.CommandContext(
		ctx,
		r.FfmpegBin,
		"-hide_banner",
		"-loglevel", "error",
		"-i", "pipe:0",
		"-vn",
		"-c:a", "libmp3lame",
		"-q:a", "2",
		"-f", "mp3",
		"pipe:1",
	)

	pr, pw := io.Pipe()
	var ytErr, ffErr cappedBuffer
	ytCmd.Stdout = pw
	ytCmd.Stderr = &ytErr
	ffCmd.Stdin = pr
	ffCmd.Stdout = w
	ffCmd.Stderr = &ffErr

	if err := ffCmd.Start(); err != nil {
		_ = pr.Close()
		_ = pw.Close()
		return fmt.Errorf("failed to start ffmpeg: %w", err)
	}
	if err := ytCmd.Start(); err != nil {
		_ = pr.Close()
		_ = pw.Close()
		cancel()
		_ = ffCmd.Wait()
		return fmt.Errorf("failed to start yt-dlp: %w", err)
	}

	ytDone := make(chan error, 1)
	go func() {
		err := ytCmd.Wait()
		_ = pw.CloseWithError(err)
		ytDone <- err
	}()

	ffWaitErr := ffCmd.Wait()
	_ = pr.Close()
	if ffWaitErr != nil {
		cancel()
	}
	ytWaitErr := <-ytDone

	if ctx.Err() != nil && errors.Is(ctx.Err(), context.Canceled) {
		return ctx.Err()
	}
	if ytWaitErr != nil {
		msg := strings.TrimSpace(ytErr.String())
		if msg == "" {
			msg = ytWaitErr.Error()
		}
		return fmt.Errorf("yt-dlp failed: %s", msg)
	}
	if ffWaitErr != nil {
		msg := strings.TrimSpace(ffErr.String())
		if msg == "" {
			msg = ffWaitErr.Error()
		}
		return fmt.Errorf("ffmpeg failed: %s", msg)
	}
	return nil
}

const maxStderrBytes = 4096

type cappedBuffer struct {
	buf bytes.Buffer
}

func (c *cappedBuffer) Write(p []byte) (int, error) {
	rem := maxStderrBytes - c.buf.Len()
	if rem > 0 {
		if len(p) > rem {
			c.buf.Write(p[:rem])
		} else {
			c.buf.Write(p)
		}
	}
	return len(p), nil
}

func (c *cappedBuffer) String() string {
	return c.buf.String()
}
