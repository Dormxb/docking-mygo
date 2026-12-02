//go:build docking_e2e && windows

// Package e2e drives the demo's real MyGo windows through its opt-in
// automation socket. Run with: go test -tags docking_e2e ./e2e
package e2e

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type rect struct {
	X, Y, Width, Height float64
}

type window struct {
	ID            int
	Title         string
	Bounds        rect
	ContentBounds rect
}

type node struct {
	ID     string
	Key    string
	Label  string
	Bounds rect
	States []string
}

type client struct {
	conn net.Conn
	r    *bufio.Reader
	next int
}

func (c *client) call(method string, params any, out any) error {
	c.next++
	req := map[string]any{"id": c.next, "method": method}
	if params != nil {
		req["params"] = params
	}
	data, err := json.Marshal(req)
	if err != nil {
		return err
	}
	_ = c.conn.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err := c.conn.Write(append(data, '\n')); err != nil {
		return err
	}
	line, err := c.r.ReadBytes('\n')
	if err != nil {
		return err
	}
	var reply struct {
		Result json.RawMessage
		Error  *struct{ Code, Message string }
	}
	if err := json.Unmarshal(line, &reply); err != nil {
		return err
	}
	if reply.Error != nil {
		return fmt.Errorf("%s: %s", reply.Error.Code, reply.Error.Message)
	}
	if out != nil {
		return json.Unmarshal(reply.Result, out)
	}
	return nil
}

func (c *client) windows() ([]window, error) {
	var result struct{ Windows []window }
	err := c.call("windows", nil, &result)
	return result.Windows, err
}

func (c *client) tree(id int) ([]node, error) {
	var result struct{ Nodes []node }
	err := c.call("tree", map[string]any{"window": id}, &result)
	return result.Nodes, err
}

func (c *client) input(id int, events ...map[string]any) error {
	return c.call("input", map[string]any{"window": id, "events": events}, nil)
}

func (c *client) capture(id int) (image.Image, error) {
	var result struct{ PNG []byte }
	if err := c.call("capture", map[string]any{"window": id}, &result); err != nil {
		return nil, err
	}
	return png.Decode(bytes.NewReader(result.PNG))
}

func event(kind string, x, y float64) map[string]any {
	return map[string]any{"type": kind, "x": x, "y": y}
}

func findNode(nodes []node, key, label string) (node, bool) {
	for _, n := range nodes {
		if (key != "" && n.Key == key) || (label != "" && n.Label == label) {
			return n, true
		}
	}
	return node{}, false
}

func waitFor(t *testing.T, description string, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", description)
}

func TestNativeFloatingAndDocking(t *testing.T) {
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	exe, sock := filepath.Join(dir, "demo.exe"), filepath.Join(dir, "s.sock")
	build := exec.Command("go", "build", "-tags", "e2e", "-o", exe, "./cmd/demo")
	build.Dir = root
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build demo: %v\n%s", err, output)
	}
	app := exec.Command(exe)
	app.Dir = root
	app.Env = append(os.Environ(), "MYGO_AUTOMATION="+sock)
	if err := app.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Process.Kill(); _ = app.Wait() })

	var conn net.Conn
	waitFor(t, "automation socket", func() bool {
		conn, err = net.DialTimeout("unix", sock, 200*time.Millisecond)
		return err == nil
	})
	t.Cleanup(func() { _ = conn.Close() })
	c := &client{conn: conn, r: bufio.NewReader(conn)}
	var main window
	waitFor(t, "main window", func() bool {
		windows, err := c.windows()
		if err == nil && len(windows) == 1 {
			main = windows[0]
			return true
		}
		return false
	})
	var initial []node
	waitFor(t, "inspector content", func() bool {
		initial, err = c.tree(main.ID)
		_, ok := findNode(initial, "panel-tab:inspector", "")
		return err == nil && ok
	})
	checkbox, ok := findNode(initial, "", "Visible")
	if !ok {
		t.Fatal("inspector checkbox missing")
	}
	if err := c.call("act", map[string]any{"window": main.ID, "id": checkbox.ID, "action": "press"}, nil); err != nil {
		t.Fatal(err)
	}
	if err := c.call("idle", map[string]any{"window": main.ID, "timeout": 3000}, nil); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "checkbox change to be drawn", func() bool {
		nodes, err := c.tree(main.ID)
		check, found := findNode(nodes, "", "Visible")
		return err == nil && found && !strings.Contains(strings.Join(check.States, ","), "checked")
	})

	t.Run("held-preview-and-escape", func(t *testing.T) {
		nodes, err := c.tree(main.ID)
		if err != nil {
			t.Fatal(err)
		}
		header, ok := findNode(nodes, "panel-tab:inspector", "")
		if !ok {
			t.Fatal("missing docked title")
		}
		before, err := c.capture(main.ID)
		if err != nil {
			t.Fatal(err)
		}
		x, y := header.Bounds.X+header.Bounds.Width/2, header.Bounds.Y+header.Bounds.Height/2
		outX, outY := main.ContentBounds.Width+180, 260.0
		if err := c.input(main.ID, event("pointerDown", x, y), event("pointerMove", outX, outY)); err != nil {
			t.Fatal(err)
		}
		waitFor(t, "floating window during held drag", func() bool {
			windows, err := c.windows()
			return err == nil && len(windows) == 2
		})
		if err := c.input(main.ID, event("pointerMove", 8, 250)); err != nil {
			t.Fatal(err)
		}
		waitFor(t, "visible left docking preview before release", func() bool {
			after, err := c.capture(main.ID)
			if err != nil || before.Bounds() != after.Bounds() {
				return false
			}
			bounds := before.Bounds()
			changed, total := 0, 0
			for y := bounds.Dy() / 3; y < bounds.Dy()/2; y += 3 {
				for x := bounds.Dx() / 12; x < bounds.Dx()/6; x += 3 {
					r1, g1, b1, _ := before.At(x, y).RGBA()
					r2, g2, b2, _ := after.At(x, y).RGBA()
					if absDiff(r1, r2)+absDiff(g1, g2)+absDiff(b1, b2) > 6000 {
						changed++
					}
					total++
				}
			}
			return changed > total/3
		})
		if err := c.input(main.ID, map[string]any{"type": "key", "key": "Escape"}, event("pointerUp", 8, 250)); err != nil {
			t.Fatal(err)
		}
		waitFor(t, "cancelled drag to restore the original dock and panel state", func() bool {
			windows, err := c.windows()
			if err != nil || len(windows) != 1 {
				return false
			}
			nodes, err := c.tree(main.ID)
			header, found := findNode(nodes, "panel-tab:inspector", "")
			check, hasCheck := findNode(nodes, "", "Visible")
			return err == nil && found && header.Bounds.X > main.ContentBounds.Width*0.6 && hasCheck &&
				!strings.Contains(strings.Join(check.States, ","), "checked")
		})
	})

	t.Run("held-drag-out-and-back", func(t *testing.T) {
		nodes, err := c.tree(main.ID)
		if err != nil {
			t.Fatal(err)
		}
		header, ok := findNode(nodes, "panel-tab:inspector", "")
		if !ok {
			t.Fatal("missing docked title")
		}
		x, y := header.Bounds.X+header.Bounds.Width/2, header.Bounds.Y+header.Bounds.Height/2
		outX, outY := main.ContentBounds.Width+180, 260.0
		if err := c.input(main.ID, event("pointerDown", x, y), event("pointerMove", outX, outY)); err != nil {
			t.Fatal(err)
		}
		var live window
		waitFor(t, "floating window before pointer release", func() bool {
			windows, err := c.windows()
			if err != nil {
				return false
			}
			for _, w := range windows {
				if w.ID != main.ID && w.Title == "Inspector" {
					live = w
					return true
				}
			}
			return false
		})
		start := live.Bounds
		if err := c.input(main.ID, event("pointerMove", outX+110, outY+30)); err != nil {
			t.Fatal(err)
		}
		waitFor(t, "held floating window to follow the pointer", func() bool {
			windows, err := c.windows()
			if err != nil {
				return false
			}
			for _, w := range windows {
				if w.ID == live.ID {
					live = w
					return w.Bounds.X > start.X+70
				}
			}
			return false
		})
		targetX, targetY := main.ContentBounds.Width/2, 60.0
		if err := c.input(main.ID, event("pointerMove", targetX, targetY), event("pointerUp", targetX, targetY)); err != nil {
			t.Fatal(err)
		}
		waitFor(t, "continuous gesture to redock", func() bool {
			windows, err := c.windows()
			if err != nil || len(windows) != 1 {
				return false
			}
			nodes, err := c.tree(main.ID)
			header, ok := findNode(nodes, "panel-tab:inspector", "")
			return err == nil && ok && header.Bounds.Y < 100
		})
	})

	for _, edge := range []string{"left", "right", "top", "bottom"} {
		t.Run(edge, func(t *testing.T) {
			var header node
			waitFor(t, "docked inspector", func() bool {
				nodes, err := c.tree(main.ID)
				header, ok = findNode(nodes, "panel-tab:inspector", "")
				return err == nil && ok
			})
			startX, startY := header.Bounds.X+header.Bounds.Width/2, header.Bounds.Y+header.Bounds.Height/2
			outX, outY := main.ContentBounds.Width+180, 260.0
			if err := c.input(main.ID, event("pointerDown", startX, startY), event("pointerMove", outX, outY), event("pointerUp", outX, outY)); err != nil {
				t.Fatal(err)
			}
			var float window
			waitFor(t, "independent inspector window", func() bool {
				windows, err := c.windows()
				if err != nil {
					return false
				}
				for _, w := range windows {
					if w.ID != main.ID && w.Title == "Inspector" {
						float = w
						return true
					}
				}
				return false
			})
			var floatingHeader node
			waitFor(t, "floating inspector content", func() bool {
				nodes, err := c.tree(float.ID)
				floatingHeader, ok = findNode(nodes, "panel-tab:inspector", "")
				check, hasCheck := findNode(nodes, "", "Visible")
				return err == nil && ok && hasCheck && !strings.Contains(strings.Join(check.States, ","), "checked")
			})
			targetX, targetY := main.ContentBounds.X+8, main.ContentBounds.Y+250
			switch edge {
			case "right":
				targetX = main.ContentBounds.X + main.ContentBounds.Width - 8
			case "top":
				targetX, targetY = main.ContentBounds.X+main.ContentBounds.Width/2, main.ContentBounds.Y+60
			case "bottom":
				targetX, targetY = main.ContentBounds.X+main.ContentBounds.Width/2, main.ContentBounds.Y+main.ContentBounds.Height-8
			}
			x, y := floatingHeader.Bounds.X+40, floatingHeader.Bounds.Y+19
			if err := c.input(float.ID, event("pointerDown", x, y), event("pointerMove", targetX-float.ContentBounds.X, targetY-float.ContentBounds.Y)); err != nil {
				t.Fatal(err)
			}
			windows, err := c.windows()
			if err != nil {
				t.Fatal(err)
			}
			for _, w := range windows {
				if w.ID == float.ID {
					float = w
				}
			}
			if err := c.input(float.ID, event("pointerUp", targetX-float.ContentBounds.X, targetY-float.ContentBounds.Y)); err != nil {
				t.Fatal(err)
			}
			waitFor(t, "window to redock", func() bool {
				windows, err := c.windows()
				return err == nil && len(windows) == 1
			})
			waitFor(t, "panel at the requested edge with retained state", func() bool {
				nodes, err := c.tree(main.ID)
				header, ok = findNode(nodes, "panel-tab:inspector", "")
				check, hasCheck := findNode(nodes, "", "Visible")
				if err != nil || !ok || !hasCheck || strings.Contains(strings.Join(check.States, ","), "checked") {
					return false
				}
				switch edge {
				case "left":
					return header.Bounds.X < main.ContentBounds.Width*0.2
				case "right":
					return header.Bounds.X > main.ContentBounds.Width*0.6
				case "top":
					return header.Bounds.Y < 100
				case "bottom":
					return header.Bounds.Y > main.ContentBounds.Height*0.5
				}
				return false
			})
		})
	}

	t.Run("close-and-restore", func(t *testing.T) {
		nodes, err := c.tree(main.ID)
		if err != nil {
			t.Fatal(err)
		}
		header, ok := findNode(nodes, "panel-tab:inspector", "")
		if !ok {
			t.Fatal("inspector title missing")
		}
		x, y := header.Bounds.X+header.Bounds.Width/2, header.Bounds.Y+header.Bounds.Height/2
		outX, outY := main.ContentBounds.Width+180, 260.0
		if err := c.input(main.ID, event("pointerDown", x, y), event("pointerMove", outX, outY), event("pointerUp", outX, outY)); err != nil {
			t.Fatal(err)
		}
		var float window
		waitFor(t, "floating window", func() bool {
			windows, err := c.windows()
			if err != nil {
				return false
			}
			for _, w := range windows {
				if w.ID != main.ID && w.Title == "Inspector" {
					float = w
					return true
				}
			}
			return false
		})
		var closeButton node
		waitFor(t, "floating close button", func() bool {
			nodes, err := c.tree(float.ID)
			closeButton, ok = findNode(nodes, "close:inspector", "")
			return err == nil && ok
		})
		if err := c.call("act", map[string]any{"window": float.ID, "id": closeButton.ID, "action": "press"}, nil); err != nil {
			t.Fatal(err)
		}
		waitFor(t, "floating window to close", func() bool {
			windows, err := c.windows()
			return err == nil && len(windows) == 1
		})
		if err := c.call("act", map[string]any{"window": main.ID, "key": "show:inspector", "action": "press"}, nil); err != nil {
			t.Fatal(err)
		}
		var restored window
		waitFor(t, "floating window to reopen", func() bool {
			windows, err := c.windows()
			if err != nil {
				return false
			}
			for _, w := range windows {
				if w.ID != main.ID && w.Title == "Inspector" {
					restored = w
					return true
				}
			}
			return false
		})
		waitFor(t, "restored panel state", func() bool {
			nodes, err := c.tree(restored.ID)
			check, found := findNode(nodes, "", "Visible")
			return err == nil && found && !strings.Contains(strings.Join(check.States, ","), "checked")
		})
	})
}

func absDiff(a, b uint32) uint32 {
	if a > b {
		return a - b
	}
	return b - a
}
