package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type BuildFunc func() (string, error)
type ServeFunc func(dir string, host string, port int, logCh chan<- string) (func() error, error)
type ClearFunc func() (string, error)

type Model struct {
	buildFn BuildFunc
	serveFn ServeFunc
	clearFn ClearFunc
	stopFn  func() error

	host        string
	port        int
	outputDir   string
	serverReady bool
	building    bool
	clearing    bool

	logCh chan string
	logs  []string

	status string
}

type logMsg string

type buildDoneMsg struct {
	output string
	err    error
}

type clearDoneMsg struct {
	output string
	err    error
}

type serverStartedMsg struct {
	stop func() error
	err  error
}

type serverStoppedMsg struct {
	err error
}

type buildServeMsg struct {
	output   string
	buildErr error
	stop     func() error
	serveErr error
}

func NewModel(buildFn BuildFunc, serveFn ServeFunc, clearFn ClearFunc, host string, port int) Model {
	return Model{
		buildFn: buildFn,
		serveFn: serveFn,
		clearFn: clearFn,
		host:    host,
		port:    port,
		status:  "idle",
		logCh:   make(chan string, 256),
		logs:    []string{},
	}
}

func (m Model) Init() tea.Cmd {
	return m.listenLogs()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case logMsg:
		m.appendLog(string(msg))
		return m, m.listenLogs()
	case buildDoneMsg:
		m.building = false
		if msg.err != nil {
			m.status = "build failed"
			m.appendLog("Build failed: " + msg.err.Error())
			return m, nil
		}
		m.outputDir = msg.output
		m.status = "build complete"
		m.appendLog("Build complete.")
		return m, nil
	case clearDoneMsg:
		m.clearing = false
		if msg.err != nil {
			m.status = "clear failed"
			m.appendLog("Clear failed: " + msg.err.Error())
			return m, nil
		}
		m.outputDir = ""
		m.status = "cleared"
		m.appendLog("Output cleared: " + msg.output)
		return m, nil
	case buildServeMsg:
		m.building = false
		if msg.buildErr != nil {
			m.status = "build failed"
			m.appendLog("Build failed: " + msg.buildErr.Error())
			return m, nil
		}
		m.outputDir = msg.output
		if msg.serveErr != nil {
			m.status = "server error"
			m.appendLog("Server error: " + msg.serveErr.Error())
			return m, nil
		}
		m.stopFn = msg.stop
		m.serverReady = true
		m.status = "serving"
		m.appendLog(fmt.Sprintf("Serving http://%s:%d", m.host, m.port))
		return m, nil
	case serverStartedMsg:
		if msg.err != nil {
			m.status = "server error"
			m.appendLog("Server error: " + msg.err.Error())
			return m, nil
		}
		m.stopFn = msg.stop
		m.serverReady = true
		m.status = "serving"
		m.appendLog(fmt.Sprintf("Serving http://%s:%d", m.host, m.port))
		return m, nil
	case serverStoppedMsg:
		if msg.err != nil {
			m.appendLog("Stop error: " + msg.err.Error())
		} else {
			m.appendLog("Server stopped.")
		}
		m.serverReady = false
		m.stopFn = nil
		m.status = "idle"
		return m, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			if m.stopFn != nil {
				_ = m.stopFn()
			}
			return m, tea.Quit
		case "b":
			if m.building {
				return m, nil
			}
			m.building = true
			m.status = "building"
			m.appendLog("Building site...")
			return m, m.buildCmd()
		case "c":
			if m.clearing {
				return m, nil
			}
			if m.building {
				m.appendLog("Build in progress. Clear skipped.")
				return m, nil
			}
			if m.clearFn == nil {
				m.appendLog("Clear unavailable.")
				return m, nil
			}
			if m.stopFn != nil {
				if err := m.stopFn(); err != nil {
					m.appendLog("Stop error: " + err.Error())
				}
				m.stopFn = nil
				m.serverReady = false
			}
			m.clearing = true
			m.status = "clearing"
			m.appendLog("Clearing output...")
			return m, m.clearCmd()
		case "s":
			if m.serverReady {
				return m, nil
			}
			m.status = "starting server"
			m.appendLog("Starting server...")
			if m.outputDir == "" {
				m.building = true
				m.appendLog("No build detected. Building first...")
				return m, m.buildThenServeCmd()
			}
			return m, m.startServerCmd()
		case "r":
			if m.serverReady {
				m.status = "restarting"
				m.appendLog("Restarting server...")
				return m, m.restartNoBuildCmd()
			}
			m.appendLog("Server is not running.")
			return m, nil
		case "R":
			m.status = "rebuilding"
			m.appendLog("Rebuilding and restarting...")
			return m, m.restartCmd()
		case "l":
			m.logs = nil
			return m, nil
		}
	}
	return m, nil
}

func (m Model) View() string {
	var out strings.Builder
	out.WriteString("qDocs (v1.1.0)\n")
	out.WriteString(fmt.Sprintf("Status: %s\n", m.status))
	if m.outputDir != "" {
		out.WriteString(fmt.Sprintf("Output: %s\n", m.outputDir))
	}
	out.WriteString(fmt.Sprintf("Server: %s (%s:%d)\n\n", boolLabel(m.serverReady), m.host, m.port))

	out.WriteString("Actions\n")
	out.WriteString(" b  Build site\n")
	out.WriteString(" c  Clear output\n")
	out.WriteString(" s  Start server\n")
	out.WriteString(" r  Restart server\n")
	out.WriteString(" R  Rebuild + restart\n")
	out.WriteString(" l  Clear logs\n")
	out.WriteString(" q  Quit\n\n")

	out.WriteString("Logs\n")
	if len(m.logs) == 0 {
		out.WriteString(" - no logs yet\n")
	} else {
		for _, line := range m.logs {
			out.WriteString(" - ")
			out.WriteString(line)
			out.WriteString("\n")
		}
	}

	return out.String()
}

func (m Model) listenLogs() tea.Cmd {
	return func() tea.Msg {
		msg, ok := <-m.logCh
		if !ok {
			return nil
		}
		return logMsg(msg)
	}
}

func (m Model) buildCmd() tea.Cmd {
	return func() tea.Msg {
		output, err := m.buildFn()
		return buildDoneMsg{output: output, err: err}
	}
}

func (m Model) clearCmd() tea.Cmd {
	return func() tea.Msg {
		output, err := m.clearFn()
		return clearDoneMsg{output: output, err: err}
	}
}

func (m Model) startServerCmd() tea.Cmd {
	return func() tea.Msg {
		stop, err := m.serveFn(m.outputDir, m.host, m.port, m.logCh)
		return serverStartedMsg{stop: stop, err: err}
	}
}

func (m Model) buildThenServeCmd() tea.Cmd {
	return func() tea.Msg {
		output, err := m.buildFn()
		if err != nil {
			return buildServeMsg{buildErr: err}
		}
		stop, serveErr := m.serveFn(output, m.host, m.port, m.logCh)
		return buildServeMsg{output: output, stop: stop, serveErr: serveErr}
	}
}

func (m Model) restartCmd() tea.Cmd {
	return func() tea.Msg {
		if m.stopFn != nil {
			if err := m.stopFn(); err != nil {
				return serverStoppedMsg{err: err}
			}
		}
		output, err := m.buildFn()
		if err != nil {
			return buildServeMsg{buildErr: err}
		}
		stop, serveErr := m.serveFn(output, m.host, m.port, m.logCh)
		return buildServeMsg{output: output, stop: stop, serveErr: serveErr}
	}
}

func (m Model) restartNoBuildCmd() tea.Cmd {
	return func() tea.Msg {
		if m.stopFn != nil {
			if err := m.stopFn(); err != nil {
				return serverStoppedMsg{err: err}
			}
		}
		if m.outputDir == "" {
			return serverStartedMsg{err: fmt.Errorf("no build output")}
		}
		stop, err := m.serveFn(m.outputDir, m.host, m.port, m.logCh)
		return serverStartedMsg{stop: stop, err: err}
	}
}

func (m *Model) appendLog(line string) {
	if line == "" {
		return
	}
	m.logs = append(m.logs, line)
	if len(m.logs) > 12 {
		m.logs = m.logs[len(m.logs)-12:]
	}
}

func boolLabel(value bool) string {
	if value {
		return "running"
	}
	return "stopped"
}
