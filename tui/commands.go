package tui

import (
	"context"
	"errors"
	"fmt"
	purl "net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/netsensei/bougie/config"
	"github.com/netsensei/bougie/gemini"
	"github.com/netsensei/bougie/gopher"
	"github.com/netsensei/bougie/renderer"
)

type GopherDocumentQueryMsg struct {
	url     string
	request *gopher.Request
}

type GopherFileQueryMsg struct {
	url     string
	request *gopher.Request
}

type GeminiQueryMsg struct {
	url     string
	request *gemini.Request
}

type LocalFileQueryMsg struct {
	path string
}

type GeminiDownloadFileMsg struct {
	capsule *gemini.Capsule
	url     string
}

type GeminiRedirectQueryMsg struct {
	url string
}

type RenderMsg struct {
	scheme     string
	currentUrl string
	body       []byte
	active     int
}

type PushHistoryMsg struct {
	url string
}

type SearchMsg struct {
	url string
}

type CancelSearchMsg struct{}

type ContentReadyMsg struct {
	currentUrl string
	body       []byte
	content    string
	scheme     string
	links      []map[int]string
	active     int
}

type ViewSourceMsg struct {
}

type FileDownloadedMsg struct {
	url      string
	resource string
}

type ErrorMsg struct {
	url string
	err error
}

type BrowserModeMsg browserMode

func SetBrowserModeCmd(mode browserMode) tea.Cmd {
	return func() tea.Msg {
		return BrowserModeMsg(mode)
	}
}

func DispatchQueryCmd(target string) tea.Cmd {
	return func() tea.Msg {
		url, _ := purl.Parse(target)

		if url.Scheme == "" {
			return LocalFileQueryMsg{
				path: target,
			}
		}

		switch url.Scheme {
		case "gopher":
			request := gopher.NewRequest(url.String())

			switch request.ItemType {
			case gopher.ItemTypeBinary:
				fallthrough
			case gopher.ItemTypeDOS:
				fallthrough
			case gopher.ItemTypeGIF:
				fallthrough
			case gopher.ItemTypeHex:
				fallthrough
			case gopher.ItemTypeImage:
				return GopherFileQueryMsg{
					url:     target,
					request: request,
				}
			}

			if request.ItemType == gopher.ItemTypeSEA {
				if len(url.Query()) == 0 {
					return SearchMsg{
						url: target,
					}
				}
			}

			return GopherDocumentQueryMsg{
				url:     target,
				request: request,
			}

		case "gemini":
			request, _ := gemini.NewRequest(url.String())
			return GeminiQueryMsg{
				url:     target,
				request: request,
			}
		}

		return ErrorMsg{
			url: target,
			err: fmt.Errorf("unrecognized scheme: %v", url.Scheme),
		}
	}
}

func GeminiFetchCapsuleCmd(request *gemini.Request, url string) tea.Cmd {
	return func() tea.Msg {
		capsule, _ := gemini.FetchCapsule(request)

		switch capsule.Status {
		case 1:
			// Input required
		case 2:
			// Successful response
			if len(capsule.Body) == 0 {
				return ErrorMsg{
					url: url,
					err: fmt.Errorf("received empty document"),
				}
			}

			mimetype := strings.Split(capsule.Information, ";")[0]
			if mimetype == "" {
				mimetype = "text/gemini"
			}

			typeSubtype := strings.Split(mimetype, "/")
			if len(typeSubtype) != 2 {
				return ErrorMsg{
					url: url,
					err: fmt.Errorf("invalid mime type received: %v", mimetype),
				}
			}

			if typeSubtype[0] == "text" && typeSubtype[1] == "gemini" {
				return RenderMsg{
					scheme:     "gemini",
					currentUrl: url,
					body:       capsule.Body,
					active:     0,
				}
			} else {
				return GeminiDownloadFileMsg{
					capsule: &capsule,
					url:     url,
				}
			}

		case 3:
			if len(capsule.Information) == 0 {
				return ErrorMsg{
					url: url,
					err: fmt.Errorf("redirection with no target"),
				}
			}

			if strings.Index(capsule.Information, "gemini://") == 0 {
				base, err := purl.Parse(url)
				if err != nil {
					return ErrorMsg{
						url: url,
						err: fmt.Errorf("invalid base URL for redirection: %v", err),
					}
				}
				rel, err := purl.Parse(capsule.Information)
				if err != nil {
					return ErrorMsg{
						url: url,
						err: fmt.Errorf("invalid redirection URL: %v", err),
					}
				}
				newUrl := base.ResolveReference(rel).String()

				return GeminiRedirectQueryMsg{
					url: newUrl,
				}
			}

		case 4:
			return ErrorMsg{
				url: url,
				err: fmt.Errorf("temporary failure: %v", capsule.Information),
			}
		case 5:
			return ErrorMsg{
				url: url,
				err: fmt.Errorf("permanent failure: %v", capsule.Information),
			}
		case 6:
			return ErrorMsg{
				url: url,
				err: fmt.Errorf("client certificate required (not supported): %v", capsule.Information),
			}
		default:
			return ErrorMsg{
				url: url,
				err: fmt.Errorf("invalid status code received: %v", capsule.Status),
			}
		}

		return nil
	}
}

func GeminiRenderGemTextCmd(body []byte, currentUrl string, width int) tea.Cmd {
	return func() tea.Msg {
		gemtext, _ := gemini.Parse(body)
		links := gemtext.Links(currentUrl)
		content := renderer.RenderGemText(gemtext, gemtext.FirstLink(), width)

		return ContentReadyMsg{
			currentUrl: currentUrl,
			content:    content,
			body:       body,
			links:      links,
			scheme:     "gemini",
		}
	}
}

func LocalFileFetchContentCmd(path string) tea.Cmd {
	return func() tea.Msg {
		absPath, err := filepath.Abs(path)
		if err != nil {
			return ErrorMsg{
				url: path,
				err: fmt.Errorf("could not create absolute path for file: %w", err),
			}
		}

		if runtime.GOOS == "windows" {
			absPath = "/" + filepath.ToSlash(absPath)
		}

		if _, err := os.Stat(absPath); errors.Is(err, os.ErrNotExist) {
			return ErrorMsg{
				url: path,
				err: fmt.Errorf("file does not exist: %w", err),
			}
		}

		body, err := os.ReadFile(absPath)
		if err != nil {
			return ErrorMsg{
				url: path,
				err: fmt.Errorf("could not read file: %v", err),
			}
		}

		return ContentReadyMsg{
			currentUrl: absPath,
			content:    string(body),
			body:       body,
			scheme:     "file",
		}
	}
}

func GeminiDownloadFileCmd(capsule *gemini.Capsule, url string) tea.Cmd {
	return func() tea.Msg {
		purl, _ := purl.Parse(url)
		resource := filepath.Base(purl.Path)

		if resource == "" || resource == "/" || resource == "." {
			resource = "index.gmi"
		}

		filePath := filepath.Join(config.DownloadsDir, resource)

		err := os.WriteFile(filePath, capsule.Body, 0644)
		if err != nil {
			return ErrorMsg{
				url: url,
				err: fmt.Errorf("could not save file: %v", err),
			}
		}

		return FileDownloadedMsg{
			url:      url,
			resource: resource,
		}
	}
}

func GopherFetchRawCmd(request *gopher.Request, currentUrl string) tea.Cmd {
	return func() tea.Msg {
		ctx := context.TODO()
		response, err := request.Do(ctx)
		if err != nil {
			return ErrorMsg{
				url: currentUrl,
				err: fmt.Errorf("could not reach gopher server: %v", err),
			}
		}

		// Process the response
		switch request.ItemType {
		case gopher.ItemTypeText:
			return ContentReadyMsg{
				currentUrl: currentUrl,
				content:    string(response.Body),
				body:       response.Body,
				scheme:     "gopher",
			}

		case gopher.ItemTypeSEA, gopher.ItemTypeDirectory:
			return RenderMsg{
				scheme:     "gopher",
				currentUrl: currentUrl,
				body:       response.Body,
				active:     0,
			}
		}

		return ErrorMsg{
			url: currentUrl,
			err: fmt.Errorf("invalid gopher item type: %v", request.ItemType),
		}
	}
}

func RenderCmd(scheme string, currentUrl string, doc []byte, active int, width int) tea.Cmd {
	return func() tea.Msg {
		switch scheme {
		case "gopher":
			directory, _ := gopher.Parse([]byte(doc))
			if active == 0 {
				active = directory.FirstLink()
			}
			content := renderer.RenderGopherDirectory(directory, active, width)

			return ContentReadyMsg{
				currentUrl: currentUrl,
				content:    content,
				body:       doc,
				active:     active,
				links:      directory.Links(),
				scheme:     scheme,
			}

		case "gemini":
			gemtext, _ := gemini.Parse([]byte(doc))
			if active == 0 {
				active = gemtext.FirstLink()
			}
			content := renderer.RenderGemText(gemtext, active, width)

			return ContentReadyMsg{
				currentUrl: currentUrl,
				content:    content,
				body:       doc,
				active:     active,
				links:      gemtext.Links(currentUrl),
				scheme:     scheme,
			}

		default:
			return ErrorMsg{
				url: currentUrl,
				err: fmt.Errorf("invalid scheme for rendering: %v", scheme),
			}
		}
	}
}

func GopherRenderDirectoryCmd(body []byte, currentUrl string, width int) tea.Cmd {
	return func() tea.Msg {
		directory, _ := gopher.Parse(body)
		links := directory.Links()
		content := renderer.RenderGopherDirectory(directory, directory.FirstLink(), width)

		return ContentReadyMsg{
			currentUrl: currentUrl,
			content:    content,
			body:       body,
			links:      links,
			scheme:     "gopher",
		}
	}
}

func GopherDownloadFileCmd(request *gopher.Request, url string) tea.Cmd {
	return func() tea.Msg {
		resource := filepath.Base(request.Selector)

		ctx := context.TODO()
		response, err := request.Do(ctx)
		if err != nil {
			return ErrorMsg{
				url: url,
				err: fmt.Errorf("could not reach gopher server: %v", err),
			}
		}

		filePath := filepath.Join(config.DownloadsDir, resource)

		err = os.WriteFile(filePath, response.Body, 0644)
		if err != nil {
			return ErrorMsg{
				url: url,
				err: fmt.Errorf("could not save file: %v", err),
			}
		}

		return FileDownloadedMsg{
			url:      url,
			resource: resource,
		}
	}
}

func ViewSourceCmd() tea.Cmd {
	return func() tea.Msg {
		return ViewSourceMsg{}
	}
}

func CancelSearchCmd() tea.Cmd {
	return func() tea.Msg {
		return CancelSearchMsg{}
	}
}

func PushHistoryCmd(url string) tea.Cmd {
	return func() tea.Msg {
		return PushHistoryMsg{
			url: url,
		}
	}
}
