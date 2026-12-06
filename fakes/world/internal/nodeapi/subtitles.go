package nodeapi

import (
	"context"
	"net/http"
)

// SetSubtitleKey stores key as the subtitle provider's key, which the
// Subtitles holder checks with the provider first.
func SetSubtitleKey(ctx context.Context, c *http.Client, baseURL, apiKey, provider, key string) error {
	return call(ctx, c, request{
		what: "key subtitle provider " + provider, method: http.MethodPut, url: baseURL + "/api/v1/subtitles/providers/" + provider + "/key",
		header: apiKeyHeader(apiKey), body: map[string]string{"key": key}, want: http.StatusOK,
	}, nil)
}

// SearchSubtitle searches for the file's subtitle for want ahead of the
// schedule, as an Admin's Search does.
func SearchSubtitle(ctx context.Context, c *http.Client, baseURL, apiKey, file, want string) error {
	return call(ctx, c, request{
		what: "search for file " + file + "'s " + want + " subtitle", method: http.MethodPost, url: baseURL + "/api/v1/files/" + file + "/subtitles/" + want + "/search",
		header: apiKeyHeader(apiKey), want: http.StatusAccepted,
	}, nil)
}

// FileWants is a library file's Wanted Languages as the Work's subtitles
// read them.
type FileWants struct {
	FileID string `json:"fileId"`
	Path   string `json:"path"`
	Wants  []struct {
		Want  string `json:"want"`
		State struct {
			Kind    string  `json:"kind"`
			Missing *string `json:"missing"`
		} `json:"state"`
	} `json:"wants"`
}

// WorkSubtitles are the Work's files, each with its Wanted Languages.
func WorkSubtitles(ctx context.Context, c *http.Client, baseURL, apiKey, work string) ([]FileWants, error) {
	var out struct {
		Files []FileWants `json:"files"`
	}
	err := call(ctx, c, request{
		what: "read the subtitles of Work " + work, method: http.MethodGet, url: baseURL + "/api/v1/works/" + work + "/subtitles",
		header: apiKeyHeader(apiKey), want: http.StatusOK,
	}, &out)
	return out.Files, err
}

// UploadSubtitle uploads text, named name, as the file's subtitle for
// want, and answers the attempt's id.
func UploadSubtitle(ctx context.Context, c *http.Client, baseURL, apiKey, file, want, name string, text []byte) (string, error) {
	var started struct {
		AttemptID string `json:"attemptId"`
	}
	err := call(ctx, c, request{
		what: "upload a subtitle to file " + file, method: http.MethodPost, url: baseURL + "/api/v1/files/" + file + "/subtitles/" + want + "/upload",
		header: apiKeyHeader(apiKey), body: map[string]any{"name": name, "bytes": text}, want: http.StatusAccepted,
	}, &started)
	return started.AttemptID, err
}

// SubtitleAttempt is an upload's or a pick's step, and the upload a
// failed timing check left to keep.
type SubtitleAttempt struct {
	Step     string  `json:"step"`
	UploadID *string `json:"uploadId"`
}

// ReadSubtitleAttempt reads the file's attempt.
func ReadSubtitleAttempt(ctx context.Context, c *http.Client, baseURL, apiKey, file, attempt string) (SubtitleAttempt, error) {
	var out SubtitleAttempt
	err := call(ctx, c, request{
		what: "read subtitle attempt " + attempt, method: http.MethodGet, url: baseURL + "/api/v1/files/" + file + "/subtitles/attempts/" + attempt,
		header: apiKeyHeader(apiKey), want: http.StatusOK,
	}, &out)
	return out, err
}

// KeepSubtitleUpload writes the file's upload beside its video though its
// timing check failed.
func KeepSubtitleUpload(ctx context.Context, c *http.Client, baseURL, apiKey, file, upload string) error {
	return call(ctx, c, request{
		what: "keep subtitle upload " + upload, method: http.MethodPost, url: baseURL + "/api/v1/files/" + file + "/subtitles/uploads/" + upload + "/keep",
		header: apiKeyHeader(apiKey), want: http.StatusNoContent,
	}, nil)
}
