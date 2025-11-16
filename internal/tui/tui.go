package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/siddharth200119/db-manager.git/internal/config"
)

var (
	titleStyle        = lipgloss.NewStyle().MarginLeft(2)
	itemStyle         = lipgloss.NewStyle().PaddingLeft(4)
	selectedItemStyle = lipgloss.NewStyle().PaddingLeft(2).Foreground(lipgloss.Color("170"))
	paginationStyle   = list.DefaultStyles().PaginationStyle.PaddingLeft(4)
	helpStyle         = list.DefaultStyles().HelpStyle.PaddingLeft(4).PaddingBottom(1)
	quitTextStyle     = lipgloss.NewStyle().Margin(1, 0, 2, 4)
)

type model struct {
	state       string
	dialect     config.Dialect
	useEnv      bool
	envMapping  map[string]string
	directCreds *config.DirectCredentials
	list        list.Model
	inputs      []textinput.Model
	focused     int
	err         error
}

type item struct {
	title, desc string
}

func (i item) FilterValue() string { return i.title }
func (i item) Title() string       { return i.title }
func (i item) Description() string { return i.desc }

func initialModel() model {
	items := []list.Item{
		item{title: "PostgreSQL", desc: "PostgreSQL database"},
		item{title: "MySQL", desc: "MySQL database"},
		item{title: "SQLite", desc: "SQLite database"},
	}

	const defaultWidth = 60
	const defaultHeight = 14

	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = selectedItemStyle
	delegate.Styles.SelectedDesc = selectedItemStyle
	delegate.Styles.NormalTitle = itemStyle
	delegate.Styles.NormalDesc = itemStyle

	l := list.New(items, delegate, defaultWidth, defaultHeight)
	l.Title = "Select Database Type"
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)
	l.Styles.Title = titleStyle
	l.Styles.PaginationStyle = paginationStyle
	l.Styles.HelpStyle = helpStyle

	return model{
		state:      "dialect",
		list:       l,
		envMapping: make(map[string]string),
		directCreds: &config.DirectCredentials{},
	}
}

func (m model) Init() tea.Cmd {
	// Enter alt screen and get window size
	return tea.Batch(
		tea.EnterAltScreen,
		tea.WindowSize(),
	)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		width := msg.Width
		height := msg.Height
		if width == 0 {
			width = 80 // Default width
		}
		if height == 0 {
			height = 24 // Default height
		}
		m.list.SetWidth(width)
		m.list.SetHeight(height - 4) // Leave room for title and help
		// Update the list with the window size message so it can render
		var cmd tea.Cmd
		m.list, cmd = m.list.Update(msg)
		return m, cmd

	case tea.KeyMsg:
		switch m.state {
		case "dialect":
			switch msg.String() {
			case "ctrl+c", "q":
				return m, tea.Quit
			case "enter":
				i, ok := m.list.SelectedItem().(item)
				if ok {
					switch i.title {
					case "PostgreSQL":
						m.dialect = config.DialectPostgres
					case "MySQL":
						m.dialect = config.DialectMySQL
					case "SQLite":
						m.dialect = config.DialectSQLite
					}
					m.state = "credential_source"
					items := []list.Item{
						item{title: "Use .env file", desc: "Read credentials from environment variables"},
						item{title: "Enter credentials manually", desc: "Enter database credentials directly"},
					}
					m.list.SetItems(items)
					m.list.Title = "Select Credential Source"
					return m, nil
				}
			}
			var cmd tea.Cmd
			m.list, cmd = m.list.Update(msg)
			return m, cmd

		case "credential_source":
			switch msg.String() {
			case "ctrl+c", "q":
				return m, tea.Quit
			case "enter":
				i, ok := m.list.SelectedItem().(item)
				if ok {
					if i.title == "Use .env file" {
						m.useEnv = true
						m.state = "env_mapping"
						cmd := m.initEnvMapping()
						return m, cmd
					} else {
						m.useEnv = false
						m.state = "manual_credentials"
						cmd := m.initManualCredentials()
						return m, cmd
					}
				}
			}
			var cmd tea.Cmd
			m.list, cmd = m.list.Update(msg)
			return m, cmd

		case "env_mapping", "manual_credentials":
			switch msg.String() {
			case "ctrl+c", "q":
				return m, tea.Quit
			case "enter":
				if m.focused == len(m.inputs)-1 {
					// Last input, collect values and move to summary
					m.collectValues()
					m.state = "summary"
					return m, nil
				}
				m.nextInput()
			case "shift+tab":
				m.prevInput()
			case "tab":
				m.nextInput()
			}
			return m.updateInputs(msg)

		case "summary":
			switch msg.String() {
			case "ctrl+c", "q":
				m.err = fmt.Errorf("cancelled by user")
				return m, tea.Quit
			case "y", "Y":
				// User confirmed, quit and return config
				return m, tea.Quit
			case "n", "N":
				// Go back to start
				return initialModel(), nil
			}
		}
	}

	return m, nil
}

func (m *model) initEnvMapping() tea.Cmd {
	m.inputs = make([]textinput.Model, 0)
	m.focused = 0

	var inputs []textinput.Model
	var cmds []tea.Cmd

	switch m.dialect {
	case config.DialectPostgres:
		fields := []struct {
			key, placeholder string
		}{
			{"DB_HOST", "DB_HOST"},
			{"DB_PORT", "DB_PORT"},
			{"DB_USER", "DB_USER"},
			{"DB_PASSWORD", "DB_PASSWORD"},
			{"DB_NAME", "DB_NAME"},
			{"DB_SSLMODE", "DB_SSLMODE (default: disable)"},
		}
		for _, f := range fields {
			ti := textinput.New()
			ti.Placeholder = f.placeholder
			ti.Focus()
			ti.CharLimit = 100
			ti.Width = 50
			if f.key == "DB_HOST" {
				ti.Focus()
			}
			inputs = append(inputs, ti)
			cmds = append(cmds, textinput.Blink)
		}
		m.envMapping = map[string]string{
			"DB_HOST":     "",
			"DB_PORT":     "",
			"DB_USER":     "",
			"DB_PASSWORD": "",
			"DB_NAME":     "",
			"DB_SSLMODE":  "",
		}

	case config.DialectMySQL:
		fields := []struct {
			key, placeholder string
		}{
			{"DB_HOST", "DB_HOST"},
			{"DB_PORT", "DB_PORT"},
			{"DB_USER", "DB_USER"},
			{"DB_PASSWORD", "DB_PASSWORD"},
			{"DB_NAME", "DB_NAME"},
		}
		for _, f := range fields {
			ti := textinput.New()
			ti.Placeholder = f.placeholder
			ti.Focus()
			ti.CharLimit = 100
			ti.Width = 50
			if f.key == "DB_HOST" {
				ti.Focus()
			}
			inputs = append(inputs, ti)
			cmds = append(cmds, textinput.Blink)
		}
		m.envMapping = map[string]string{
			"DB_HOST":     "",
			"DB_PORT":     "",
			"DB_USER":     "",
			"DB_PASSWORD": "",
			"DB_NAME":     "",
		}

	case config.DialectSQLite:
		ti := textinput.New()
		ti.Placeholder = "DB_PATH"
		ti.Focus()
		ti.CharLimit = 200
		ti.Width = 50
		inputs = append(inputs, ti)
		cmds = append(cmds, textinput.Blink)
		m.envMapping = map[string]string{
			"DB_PATH": "",
		}
	}

	m.inputs = inputs
	return tea.Batch(cmds...)
}

func (m *model) initManualCredentials() tea.Cmd {
	m.inputs = make([]textinput.Model, 0)
	m.focused = 0

	var inputs []textinput.Model
	var cmds []tea.Cmd

	switch m.dialect {
	case config.DialectPostgres:
		fields := []string{"Host", "Port", "User", "Password", "DB Name", "SSL Mode"}
		for i, f := range fields {
			ti := textinput.New()
			ti.Placeholder = f
			ti.CharLimit = 100
			ti.Width = 50
			if i == 0 {
				ti.Focus()
			}
			inputs = append(inputs, ti)
			cmds = append(cmds, textinput.Blink)
		}
		if len(inputs) > 0 {
			inputs[len(inputs)-1].Placeholder = "SSL Mode (default: disable)"
		}

	case config.DialectMySQL:
		fields := []string{"Host", "Port", "User", "Password", "DB Name"}
		for i, f := range fields {
			ti := textinput.New()
			ti.Placeholder = f
			ti.CharLimit = 100
			ti.Width = 50
			if i == 0 {
				ti.Focus()
			}
			inputs = append(inputs, ti)
			cmds = append(cmds, textinput.Blink)
		}

	case config.DialectSQLite:
		ti := textinput.New()
		ti.Placeholder = "Database Path"
		ti.Focus()
		ti.CharLimit = 200
		ti.Width = 50
		inputs = append(inputs, ti)
		cmds = append(cmds, textinput.Blink)
	}

	m.inputs = inputs
	return tea.Batch(cmds...)
}

func (m *model) updateInputs(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmds := make([]tea.Cmd, len(m.inputs))

	for i := range m.inputs {
		m.inputs[i], cmds[i] = m.inputs[i].Update(msg)
	}

	return m, tea.Batch(cmds...)
}

func (m *model) nextInput() {
	m.inputs[m.focused].Blur()
	m.focused = (m.focused + 1) % len(m.inputs)
	m.inputs[m.focused].Focus()
}

func (m *model) prevInput() {
	m.inputs[m.focused].Blur()
	m.focused--
	if m.focused < 0 {
		m.focused = len(m.inputs) - 1
	}
	m.inputs[m.focused].Focus()
}

func (m *model) collectValues() {
	if m.useEnv {
		var labels []string
		switch m.dialect {
		case config.DialectPostgres:
			labels = []string{"DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME", "DB_SSLMODE"}
		case config.DialectMySQL:
			labels = []string{"DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME"}
		case config.DialectSQLite:
			labels = []string{"DB_PATH"}
		}

		for i, label := range labels {
			if i < len(m.inputs) {
				value := strings.TrimSpace(m.inputs[i].Value())
				if value == "" {
					value = label
				}
				m.envMapping[label] = value
			}
		}
	} else {
		var labels []string
		switch m.dialect {
		case config.DialectPostgres:
			labels = []string{"host", "port", "user", "password", "dbname", "sslmode"}
		case config.DialectMySQL:
			labels = []string{"host", "port", "user", "password", "dbname"}
		case config.DialectSQLite:
			labels = []string{"path"}
		}

		for i, label := range labels {
			if i < len(m.inputs) {
				value := strings.TrimSpace(m.inputs[i].Value())
				switch label {
				case "host":
					m.directCreds.Host = value
				case "port":
					m.directCreds.Port = value
				case "user":
					m.directCreds.User = value
				case "password":
					m.directCreds.Password = value
				case "dbname":
					m.directCreds.DBName = value
				case "sslmode":
					m.directCreds.SSLMode = value
				case "path":
					m.directCreds.DBName = value
				}
			}
		}
	}
}

func (m model) View() string {
	var s strings.Builder

	switch m.state {
	case "dialect", "credential_source":
		s.WriteString("\n")
		s.WriteString(m.list.View())
		s.WriteString(helpStyle.Render("\n↑/↓: navigate • enter: select • q: quit"))

	case "env_mapping":
		s.WriteString("\n")
		s.WriteString(titleStyle.Render("Enter Environment Variable Names\n"))
		s.WriteString("\n")

		var labels []string
		switch m.dialect {
		case config.DialectPostgres:
			labels = []string{"DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME", "DB_SSLMODE"}
		case config.DialectMySQL:
			labels = []string{"DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME"}
		case config.DialectSQLite:
			labels = []string{"DB_PATH"}
		}

		for i, label := range labels {
			if i < len(m.inputs) {
				s.WriteString(fmt.Sprintf("%s: ", label))
				s.WriteString(m.inputs[i].View())
				s.WriteString("\n\n")
			}
		}

		s.WriteString(helpStyle.Render("\ntab: next • shift+tab: previous • enter: continue • q: quit"))

	case "manual_credentials":
		s.WriteString("\n")
		s.WriteString(titleStyle.Render("Enter Database Credentials\n"))
		s.WriteString("\n")

		var labels []string
		switch m.dialect {
		case config.DialectPostgres:
			labels = []string{"Host", "Port", "User", "Password", "DB Name", "SSL Mode"}
		case config.DialectMySQL:
			labels = []string{"Host", "Port", "User", "Password", "DB Name"}
		case config.DialectSQLite:
			labels = []string{"Database Path"}
		}

		for i, label := range labels {
			if i < len(m.inputs) {
				s.WriteString(fmt.Sprintf("%s: ", label))
				if label == "Password" {
					m.inputs[i].EchoMode = textinput.EchoPassword
					m.inputs[i].EchoCharacter = '•'
				}
				s.WriteString(m.inputs[i].View())
				s.WriteString("\n\n")
			}
		}

		s.WriteString(helpStyle.Render("\ntab: next • shift+tab: previous • enter: continue • q: quit"))

	case "summary":
		s.WriteString("\n")
		s.WriteString(titleStyle.Render("Configuration Summary\n"))
		s.WriteString("\n")

		s.WriteString(fmt.Sprintf("Database Type: %s\n", m.dialect))
		if m.useEnv {
			s.WriteString("Credential Source: .env file\n")
			s.WriteString("\nEnvironment Variable Mappings:\n")
			for k, v := range m.envMapping {
				if v != "" {
					s.WriteString(fmt.Sprintf("  %s: %s\n", k, v))
				}
			}
		} else {
			s.WriteString("Credential Source: Manual\n")
			s.WriteString("\nCredentials:\n")
			if m.dialect == config.DialectSQLite {
				s.WriteString(fmt.Sprintf("  Path: %s\n", m.directCreds.DBName))
			} else {
				s.WriteString(fmt.Sprintf("  Host: %s\n", m.directCreds.Host))
				s.WriteString(fmt.Sprintf("  Port: %s\n", m.directCreds.Port))
				s.WriteString(fmt.Sprintf("  User: %s\n", m.directCreds.User))
				s.WriteString(fmt.Sprintf("  DB Name: %s\n", m.directCreds.DBName))
			}
		}

		s.WriteString("\n")
		s.WriteString(helpStyle.Render("y: save and continue • n: start over • q: quit"))
	}

	return s.String()
}

// GetConfigFromTUI runs the TUI and returns the configuration
func GetConfigFromTUI() (*config.Config, error) {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	mdl, err := p.Run()
	if err != nil {
		return nil, err
	}

	m := mdl.(model)

	// Check if user cancelled
	if m.err != nil {
		return nil, m.err
	}

	// Check if we reached summary and user confirmed
	if m.state != "summary" {
		return nil, fmt.Errorf("configuration not completed")
	}

	// Build config from model
	cfg := &config.Config{
		Dialect: m.dialect,
		UseEnv:  m.useEnv,
	}

	if m.useEnv {
		cfg.EnvMapping = m.envMapping
	} else {
		cfg.DirectCredentials = m.directCreds
	}

	return cfg, nil
}

// unused key bindings
var _ = key.NewBinding()

