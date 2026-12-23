package ytdlp

// RawInfo is the subset of yt-dlp -J JSON output we care about.
type RawInfo struct {
	Type       string      `json:"_type"`
	ID         string      `json:"id"`
	Title      string      `json:"title"`
	Uploader   string      `json:"uploader"`
	Channel    string      `json:"channel"`
	Duration   float64     `json:"duration"`
	Thumbnail  string      `json:"thumbnail"`
	WebpageURL string      `json:"webpage_url"`
	Formats    []RawFormat `json:"formats"`
	Entries    []RawEntry  `json:"entries"`
}

type RawFormat struct {
	FormatID       string  `json:"format_id"`
	Ext            string  `json:"ext"`
	VCodec         string  `json:"vcodec"`
	ACodec         string  `json:"acodec"`
	Width          int     `json:"width"`
	Height         int     `json:"height"`
	FPS            float64 `json:"fps"`
	TBR            float64 `json:"tbr"`
	ABR            float64 `json:"abr"`
	VBR            float64 `json:"vbr"`
	Filesize       int64   `json:"filesize"`
	FilesizeApprox int64   `json:"filesize_approx"`
	Protocol       string  `json:"protocol"`
}

type RawEntry struct {
	ID         string         `json:"id"`
	Title      string         `json:"title"`
	URL        string         `json:"url"`
	WebpageURL string         `json:"webpage_url"`
	Duration   float64        `json:"duration"`
	Thumbnail  string         `json:"thumbnail"`
	Thumbnails []RawThumbnail `json:"thumbnails"`
}

type RawThumbnail struct {
	URL string `json:"url"`
}

// InfoResponse is the normalized payload returned by GET /api/info.
type InfoResponse struct {
	Type      string          `json:"type"` // "video" or "playlist"
	ID        string          `json:"id"`
	Title     string          `json:"title"`
	Uploader  string          `json:"uploader,omitempty"`
	Duration  float64         `json:"duration,omitempty"`
	Thumbnail string          `json:"thumbnail,omitempty"`
	URL       string          `json:"url"`
	Formats   []VideoOption   `json:"formats,omitempty"`
	Entries   []PlaylistEntry `json:"entries,omitempty"`
}

type VideoOption struct {
	ID             string  `json:"id"`
	Label          string  `json:"label"`
	Height         int     `json:"height"`
	FPS            float64 `json:"fps,omitempty"`
	VideoFormatID  string  `json:"videoFormatId"`
	AudioFormatID  string  `json:"audioFormatId,omitempty"`
	VideoCodec     string  `json:"videoCodec"`
	AudioCodec     string  `json:"audioCodec,omitempty"`
	Compatible     bool    `json:"compatible"`
	Recommended    bool    `json:"recommended"`
	FilesizeApprox int64   `json:"filesizeApprox,omitempty"`
}

type PlaylistEntry struct {
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	URL       string  `json:"url"`
	Duration  float64 `json:"duration,omitempty"`
	Thumbnail string  `json:"thumbnail,omitempty"`
}
