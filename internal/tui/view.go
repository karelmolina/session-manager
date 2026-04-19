package tui

import "fmt"

// View implements bubbletea.Model.
func (m Model) View() string {
	switch m.state {
	case stateLoading:
		return "Loading..."
	case stateError:
		if m.err != nil {
			return fmt.Sprintf("Error: %v\n\nCheck the database path and try again.", m.err)
		}
		return "Error occurred"
	case stateReady:
		if len(m.items) == 0 {
			return "No sessions found."
		}
		var out string
		for i, item := range m.items {
			cursor := " "
			if m.cursor == i {
				cursor = ">"
			}
			if item.kind == itemProject {
				prefix := "[+]"
				if m.expanded[item.project.ID] {
					prefix = "[-]"
				}
				out += fmt.Sprintf("%s %s %s (%d sessions)\n", cursor, prefix, item.project.Name, item.project.SessionCount)
			} else {
				sess := item.session
				out += fmt.Sprintf("%s   %s | Created: %s | Updated: %s | Messages: %d\n",
					cursor, sess.Title,
					sess.TimeCreated.Format("2006-01-02 15:04"),
					sess.TimeUpdated.Format("2006-01-02 15:04"),
					sess.MessageCount,
				)
			}
		}
		return out
	}
	return ""
}
