package main

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/light/pkg/config"
	"github.com/lantervale/light/tools/internal/driver"
)

// asked answers as light's driver does, for a window that has every element but one called missing,
// and gives the commands it was sent.
func asked(t *testing.T) (*driver.Session, *[]string) {
	t.Helper()
	var commands []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		command := strings.TrimPrefix(r.URL.Path, "/session/s1/")
		commands = append(commands, strings.TrimSpace(command+" "+string(body)))

		var value any
		switch {
		case command == "elements" && !strings.Contains(string(body), "missing"):
			value = []map[string]string{{driver.ElementKey: "e1"}}
		case command == "elements":
			value = []string{}
		case command == "screenshot":
			value = base64.StdEncoding.EncodeToString([]byte("picture"))
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"value": value})
	}))
	t.Cleanup(server.Close)

	return driver.At(server.URL, "s1", server.Client()), &commands
}

func TestATabIsOpenedClickedInAndPictured(t *testing.T) {
	s, commands := asked(t)
	v := view{address: "http://a.test/", tab: "caches", height: 300, clicks: []string{"#line"}}

	picture, err := v.taken(t.Context(), s)

	require.NoError(t, err)
	assert.Equal(t, "picture", string(picture))
	assert.Equal(t, []string{
		`window/rect {"height":760,"width":1100}`,
		`url {"url":"http://a.test/"}`,
		`light/devtools {"height":300,"open":true}`,
		`light/context {"context":"chrome"}`,
		`elements {"using":"css selector","value":"#dt-tab-caches"}`,
		`element/e1/click {}`,
		`elements {"using":"css selector","value":"#line"}`,
		`element/e1/click {}`,
		`screenshot`,
	}, *commands)
}

func TestAPageAloneOpensNoTools(t *testing.T) {
	s, commands := asked(t)

	_, err := view{address: "http://a.test/"}.taken(t.Context(), s)

	require.NoError(t, err)
	assert.NotContains(t, strings.Join(*commands, "\n"), "devtools")
}

func TestAnElementThatIsNotThereIsNamed(t *testing.T) {
	s, _ := asked(t)

	_, err := view{address: "http://a.test/", clicks: []string{"#missing"}}.taken(t.Context(), s)

	require.ErrorContains(t, err, "light's window has no #missing")
}

func TestAProfileIsOfItsAppearance(t *testing.T) {
	for _, appearance := range appearances() {
		dir, err := profileOf(appearance)
		require.NoError(t, err)
		t.Cleanup(func() { _ = os.RemoveAll(dir) })

		settings, err := config.Load(filepath.Join(dir, "config.json"))

		require.NoError(t, err)
		assert.Equal(t, appearance, settings.Appearance)
	}
}

func TestSelectorsHaveASemicolonBetweenThem(t *testing.T) {
	assert.Equal(t, []string{"#a, #b", ".c"}, selectors(" #a, #b ; .c;"))
	assert.Empty(t, selectors(""))
}

func TestAPictureIsTriedTwiceOnWindowsAndItIsSaid(t *testing.T) {
	hangs := errors.New("the GPU gave no answer")
	for _, c := range []struct {
		system string
		fails  int
		takes  int
		said   string
		err    error
	}{
		{system: "linux", takes: 1},
		{system: "linux", fails: 1, takes: 1, err: hangs},
		{system: "windows", takes: 1},
		{system: "windows", fails: 1, takes: 2, said: "look: no picture, trying again: the GPU gave no answer\n"},
		{system: "windows", fails: 2, takes: 2, said: "look: no picture, trying again: the GPU gave no answer\n", err: hangs},
	} {
		var log strings.Builder
		takes := 0

		err := tried(triesOn(c.system), &log, func() error {
			takes++
			if takes <= c.fails {
				return hangs
			}

			return nil
		})

		assert.Equal(t, c.err, err)
		assert.Equal(t, c.takes, takes)
		assert.Equal(t, c.said, log.String())
	}
}
