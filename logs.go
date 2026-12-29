package main

import (
	"bufio"
	"context"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

const (
	logTail = "300"
	logKeep = 2000 // lines remembered while the logs are open
)

var sgrRe = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(\x07|\x1b\\)?`)

// followLogs hands over the log of a container in batches until ctx ends or the container stops.
func followLogs(ctx context.Context, cid string, since time.Time, give func([]string)) error {
	args := []string{"logs", "-f", "--tail", logTail, cid}
	if !since.IsZero() { // after a restart, only what is new
		args = []string{"logs", "-f", "--since", since.UTC().Format(time.RFC3339Nano), cid}
	}
	c := exec.CommandContext(ctx, "docker", args...)
	quiet(c)
	out, err := c.StdoutPipe()
	if err != nil {
		return err
	}
	c.Stderr = c.Stdout
	if err := c.Start(); err != nil {
		return err
	}
	lines := make(chan string, 256)
	go func() {
		defer close(lines)
		r := bufio.NewReaderSize(out, 16<<10)
		for {
			b, _, err := r.ReadLine() // a line longer than the buffer comes in pieces
			if err != nil {
				return
			}
			lines <- strings.TrimRight(clean(sgrRe.ReplaceAllString(string(b), "")), " ")
		}
	}()
	// A busy container may write thousands of lines a second: join them instead of redrawing for each.
	var batch []string
	flush := time.NewTicker(100 * time.Millisecond)
	flush.Stop()
	for open := true; open; {
		select {
		case l, ok := <-lines:
			if open = ok; !ok {
				break
			}
			if len(batch) == 0 {
				flush.Reset(100 * time.Millisecond)
			}
			if batch = append(batch, l); len(batch) > logKeep {
				batch = batch[len(batch)-logKeep:]
			}
		case <-flush.C:
			flush.Stop()
			give(batch)
			batch = nil
		}
	}
	if len(batch) > 0 {
		give(batch)
	}
	return c.Wait()
}

// logView is the log of a container, shown inside the panel.
type logView struct {
	row    row
	lines  []string
	up     int // lines scrolled away from the end; 0 follows what comes
	ended  bool
	until  time.Time // when it ended
	cancel context.CancelFunc
}

func (u *ui) openLogs(r row) {
	u.log = &logView{row: r}
	u.follow()
}

// follow reads the log, or goes on where it ended.
func (u *ui) follow() {
	v := u.log
	since := v.until
	if v.cancel != nil {
		v.cancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	v.cancel, v.ended = cancel, false
	// Every message checks that this is still the log being looked at.
	send := func(f func()) {
		select {
		case u.events <- func() {
			if u.log == v && ctx.Err() == nil {
				f()
			}
		}:
		case <-ctx.Done():
		}
	}
	go func() {
		err := followLogs(ctx, v.row.cid, since, func(batch []string) {
			send(func() {
				v.lines = append(v.lines, batch...)
				if v.up > 0 {
					v.up += len(batch) // what is being read stays where it is
				}
				if n := len(v.lines) - logKeep; n > 0 {
					v.lines = append([]string(nil), v.lines[n:]...)
				}
				v.up = min(v.up, len(v.lines)-1)
			})
		})
		send(func() {
			v.ended, v.until = true, time.Now()
			if err != nil && len(v.lines) == 0 {
				u.say(danger, "No se pudieron leer los logs: "+err.Error())
			}
		})
	}()
}

func (u *ui) closeLogs() {
	u.log.cancel()
	u.log = nil
}

func (u *ui) logKey(k string) {
	v := u.log
	page := max(1, u.h-6)
	switch k {
	case "j", "\x1b[B", "\x1bOB":
		v.up--
	case "k", "\x1b[A", "\x1bOA":
		v.up++
	case "\x1b[6~", " ":
		v.up -= page
	case "\x1b[5~":
		v.up += page
	case "G", "\x1b[F":
		v.up = 0
	case "r":
		u.ask(v.row, restart)
	case "a", "b", "c", "m", "t": // the modes work here too
		u.modeKey(k)
	default:
		u.closeLogs()
		return
	}
	v.up = max(0, min(v.up, len(v.lines)-1))
}

// logLines draws the end of the log, or the part scrolled to, wrapping long lines.
func (u *ui) logLines(h int) []string {
	v := u.log
	head := []span{{heading, " " + pick("Logs de ", "Susurros de ") + v.row.app}}
	switch {
	case v.ended:
		head = append(head, span{warning, "  el contenedor se ha parado"})
	case v.up > 0:
		head = append(head, span{warning, "  en pausa, G vuelve al final"})
	default:
		head = append(head, span{muted, "  en directo"})
	}
	out := []string{spans(u.w, bg, head...)}
	h--
	if len(v.lines) == 0 {
		return append(out, spans(u.w, bg, span{muted, " Todavía no ha escrito nada."}))
	}
	room := max(1, u.w-2)
	var body []string // from the bottom up
	for i := len(v.lines) - 1 - v.up; i >= 0 && len(body) < h; i-- {
		tone := text
		if low := strings.ToLower(v.lines[i]); strings.Contains(low, "error") || strings.Contains(low, "fatal") {
			tone = danger
		} else if strings.Contains(low, "warn") {
			tone = warning
		}
		r := []rune(v.lines[i])
		var parts []string
		for first := true; first || len(r) > 0; first = false {
			n := min(room, len(r))
			parts = append(parts, spans(u.w, bg, span{tone, " " + string(r[:n])}))
			r = r[n:]
		}
		for j := len(parts) - 1; j >= 0 && len(body) < h; j-- {
			body = append(body, parts[j])
		}
	}
	for i := len(body) - 1; i >= 0; i-- {
		out = append(out, body[i])
	}
	return out
}
