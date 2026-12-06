package setup

import (
	"context"
	"fmt"
	"net/http"
	"path"
	"slices"

	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/fakes/world/internal/nodeapi"
	"github.com/jatassi/slipstream/internal/node"
)

var uploadText = []byte("1\n00:00:01,000 --> 00:00:02,000\nNot this film's lines.\n")

// Subtitles searches for every missing Wanted Language of every speech
// file in a root and waits until each settles, then uploads each of the
// Scenario's subtitle uploads, keeping one whose timing check fails, and
// waits until each is met.
func Subtitles(ctx context.Context, c *http.Client, s scenario.Scenario, ready []node.Ready, claims Claims, mediaDir string) error {
	controller := controllerURL(s, ready)
	session, err := nodeapi.SignIn(ctx, c, controller, s.Admin.Email, s.Admin.PIN)
	if err != nil {
		return err
	}
	defer func() { _ = nodeapi.SignOut(context.WithoutCancel(ctx), c, controller, session) }()
	var speech []string
	for _, f := range s.Library.Folders {
		for _, m := range f.Files {
			if name := f.Folder + "/" + m.Path; m.SpeechTrack() != nil && rooted(s, name) {
				speech = append(speech, name)
			}
		}
	}
	works, err := worksOf(ctx, c, controller, claims.APIKey, session, mediaDir, speech)
	if err != nil {
		return err
	}
	w := wants{c: c, controller: controller, apiKey: claims.APIKey, session: session, works: works, speech: speech}
	if err := w.search(ctx); err != nil {
		return err
	}
	if err := w.await(ctx, nil); err != nil {
		return err
	}
	uploaded := map[string]string{}
	for _, u := range s.Library.Subtitles.Uploads {
		fw, err := w.file(ctx, u.File)
		if err != nil {
			return err
		}
		if err := upload(ctx, c, controller, claims.APIKey, session, fw.FileID, u.Language); err != nil {
			return fmt.Errorf("upload a subtitle to %s: %w", u.File, err)
		}
		uploaded[u.File] = u.Language
	}
	return w.await(ctx, uploaded)
}

// wants reads the Wanted Languages of the speech files, each a file of
// its Work in works.
type wants struct {
	c                  *http.Client
	controller, apiKey string
	session            *http.Cookie
	works              map[string]string
	speech             []string
}

// search searches for each speech file's missing Wanted Languages.
func (w wants) search(ctx context.Context) error {
	for _, name := range w.speech {
		fw, err := w.file(ctx, name)
		if err != nil {
			return err
		}
		for _, want := range fw.Wants {
			if want.State.Kind != "missing" {
				continue
			}
			if err := nodeapi.SearchSubtitle(ctx, w.c, w.controller, w.apiKey, fw.FileID, want.Want); err != nil {
				return err
			}
		}
	}
	return nil
}

// await waits until every speech file's Wanted Language is met, or
// searched with nothing found or none passing, and met for each file in
// met, by its language.
func (w wants) await(ctx context.Context, met map[string]string) error {
	err := nodeapi.AwaitEvent(ctx, w.c, w.controller, w.session, "subtitles.changed", func() (bool, error) {
		for _, name := range w.speech {
			fw, err := w.file(ctx, name)
			if err != nil {
				return false, err
			}
			for _, want := range fw.Wants {
				st := want.State
				switch {
				case met[name] == want.Want && st.Kind != "met":
					return false, nil
				case st.Kind == "missing" && *st.Missing != "nothing_found" && *st.Missing != "none_passed":
					return false, nil
				}
			}
		}
		return true, nil
	})
	if err != nil {
		return fmt.Errorf("wait for the speech files' subtitles to settle: %w", err)
	}
	return nil
}

// file is the library file name, a folder/path, as its Work's subtitles
// read it.
func (w wants) file(ctx context.Context, name string) (nodeapi.FileWants, error) {
	fws, err := nodeapi.WorkSubtitles(ctx, w.c, w.controller, w.apiKey, w.works[name])
	if err != nil {
		return nodeapi.FileWants{}, err
	}
	if i := slices.IndexFunc(fws, func(fw nodeapi.FileWants) bool { return path.Base(fw.Path) == path.Base(name) }); i >= 0 {
		return fws[i], nil
	}
	return nodeapi.FileWants{}, fmt.Errorf("work %s's subtitles list no file %s", w.works[name], name)
}

// upload uploads uploadText as file's subtitle for want, and keeps it once
// its timing check fails.
func upload(ctx context.Context, c *http.Client, controller, apiKey string, session *http.Cookie, file, want string) error {
	attempt, err := nodeapi.UploadSubtitle(ctx, c, controller, apiKey, file, want, "upload."+want+".srt", uploadText)
	if err != nil {
		return err
	}
	var ended nodeapi.SubtitleAttempt
	if err := nodeapi.AwaitEvent(ctx, c, controller, session, "subtitles.attempt", func() (bool, error) {
		ended, err = nodeapi.ReadSubtitleAttempt(ctx, c, controller, apiKey, file, attempt)
		return ended.Step == "finished", err
	}); err != nil {
		return err
	}
	if ended.UploadID == nil {
		return nil
	}
	return nodeapi.KeepSubtitleUpload(ctx, c, controller, apiKey, file, *ended.UploadID)
}
