package tui

import (
	"context"
	"fmt"
	"net/url"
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

type GopherFileQueryCmd struct {
	url     string
	request *gopher.Request
}

type RenderGopherDirectoryMsg struct {
	url  string
	body []byte
}

type GeminiQueryMsg struct {
	url     string
	request *gemini.Request
}

type FileQueryMsg struct {
	url string
}

type RenderGemTextGeminiMsg struct {
	capsule *gemini.Capsule
	url     string
}

type SaveFileGeminiMsg struct {
	capsule *gemini.Capsule
	url     string
}

type RedirectQueryGeminiMsg struct {
	url string
}

type AddHistoryMsg struct {
	url string
}

type SearchMsg struct {
	url string
}

type CancelSearchMsg struct{}

type ReadyMsg struct {
	currentUrl string
	doc        string
	content    string
	scheme     string
	links      []map[int]string
}

type ViewSourceMsg struct {
}

type FileSavedMsg struct {
	url      string
	resource string
}

type ErrorMsg struct {
	url string
	err error
}

type RedrawMsg struct {
	content string
	active  int
}

type InitFileMsg struct {
	filePath string
}

type InitMsg struct {
	url string
}

type ModeMsg mode

func InitFileCmd(filePath string) tea.Cmd {
	return func() tea.Msg {
		return InitFileMsg{
			filePath: filePath,
		}
	}
}

func InitCmd(url string) tea.Cmd {
	return func() tea.Msg {
		return InitMsg{
			url: url,
		}
	}
}

func SetBrowserModeCmd(mode mode) tea.Cmd {
	return func() tea.Msg {
		return ModeMsg(mode)
	}
}

func ParseFilePathCmd(filePath string) tea.Cmd {
	return func() tea.Msg {
		parsed, err := url.Parse(filePath)
		if err == nil && parsed.Scheme != "" {
			return InitMsg{
				url: filePath,
			}
		}

		absPath, err := filepath.Abs(filePath)
		if err != nil {
			return ErrorMsg{
				url: filePath,
				err: fmt.Errorf("could not open file: %w", err),
			}
		}

		u := url.URL{
			Scheme: "file",
			Path:   absPath,
		}

		if runtime.GOOS == "windows" {
			u.Path = "/" + filepath.ToSlash(absPath)
		}

		return InitMsg{
			url: u.String(),
		}
	}
}

func StartQueryCmd(url string) tea.Cmd {
	return func() tea.Msg {
		purl, _ := purl.Parse(url)

		switch purl.Scheme {
		case "gopher":
			request := gopher.NewRequest(purl.String())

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
				return GopherFileQueryCmd{
					url:     url,
					request: request,
				}
			}

			if request.ItemType == gopher.ItemTypeSEA {
				if len(purl.Query()) == 0 {
					return SearchMsg{
						url: url,
					}
				}
			}

			return GopherDocumentQueryMsg{
				url:     url,
				request: request,
			}

		case "gemini":
			request, _ := gemini.NewRequest(purl.String())
			return GeminiQueryMsg{
				url:     url,
				request: request,
			}

		case "file":
			return FileQueryMsg{
				url: url,
			}
		}

		return ErrorMsg{
			url: url,
			err: fmt.Errorf("unrecognized scheme: %v", purl.Scheme),
		}
	}
}

func FetchCapsuleGeminiCmd(request *gemini.Request, url string) tea.Cmd {
	return func() tea.Msg {
		capsule, _ := gemini.FetchCapsuleGemini(request)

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
				return RenderGemTextGeminiMsg{
					capsule: &capsule,
					url:     url,
				}
			} else {
				return SaveFileGeminiMsg{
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

				return RedirectQueryGeminiMsg{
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

func RenderGemTextGeminiCmd(capsule *gemini.Capsule, currentUrl string, width int) tea.Cmd {
	return func() tea.Msg {
		gemtext, _ := gemini.Parse(capsule.Body)
		links := gemtext.Links(currentUrl)
		content := renderer.RenderGemText(gemtext, gemtext.FirstLink(), width)

		return ReadyMsg{
			currentUrl: currentUrl,
			content:    content,
			doc:        string(capsule.Body),
			links:      links,
			scheme:     "gemini",
		}
	}
}

func FetchFileContentCmd(url string) tea.Cmd {
	return func() tea.Msg {
		purl, _ := purl.Parse(url)
		data, err := os.ReadFile(purl.Path)
		if err != nil {
			return ErrorMsg{
				url: url,
				err: fmt.Errorf("could not read file: %v", err),
			}
		}

		content := string(data)
		return ReadyMsg{
			currentUrl: url,
			content:    content,
			doc:        content,
			scheme:     "file",
		}
	}
}

func SaveFileGeminiCmd(capsule *gemini.Capsule, url string) tea.Cmd {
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

		return FileSavedMsg{
			url:      url,
			resource: resource,
		}
	}
}

func FetchRawGopherCmd(request *gopher.Request, currentUrl string) tea.Cmd {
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
			body := string(response.Body)
			return ReadyMsg{
				currentUrl: currentUrl,
				content:    body,
				doc:        string(response.Body),
				scheme:     "gopher",
			}

		case gopher.ItemTypeSEA, gopher.ItemTypeDirectory:
			return RenderGopherDirectoryMsg{
				url:  currentUrl,
				body: response.Body,
			}
		}

		return ErrorMsg{
			url: currentUrl,
			err: fmt.Errorf("invalid gopher item type: %v", request.ItemType),
		}
	}
}

func RenderGopherDirectoryCmd(body []byte, currentUrl string, width int) tea.Cmd {
	return func() tea.Msg {
		directory, _ := gopher.Parse(body)
		links := directory.Links()
		content := renderer.RenderGopherDirectory(directory, directory.FirstLink(), width)

		return ReadyMsg{
			currentUrl: currentUrl,
			content:    content,
			doc:        string(body),
			links:      links,
			scheme:     "gopher",
		}
	}
}

func SaveFileGopherCmd(request *gopher.Request, url string) tea.Cmd {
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

		return FileSavedMsg{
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

func AddHistoryCmd(url string) tea.Cmd {
	return func() tea.Msg {
		return AddHistoryMsg{
			url: url,
		}
	}
}

func RedrawCmd(scheme string, currentUrl string, doc string, active int, width int) tea.Cmd {
	return func() tea.Msg {
		var content string

		switch scheme {
		case "gemini":
			gemtext, _ := gemini.Parse([]byte(doc))
			content = renderer.RenderGemText(gemtext, active, width)
		case "gopher":
			directory, _ := gopher.Parse([]byte(doc))
			content = renderer.RenderGopherDirectory(directory, active, width)
		default:
			content = doc
		}

		return RedrawMsg{
			content: content,
			active:  active,
		}
	}
}
