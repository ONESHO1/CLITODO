package models

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/ONESHO1/CLITODO/internal/handlers"
	"github.com/ONESHO1/CLITODO/internal/tools"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list" 
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/mergestat/timediff"
)

var docStyle = lipgloss.NewStyle().Margin(1, 2)

type state int

const (
	stateList state = iota
	stateAddTask
	stateAddTag
	stateDeleteTag
)

type Item struct {
	title       string
	description string
	completed   bool
	created     time.Time
	tag         string
}

func (i Item) Title() string { return i.title }
func (i Item) Description() string {
	createdTime := fmt.Sprintf("created %s", timediff.TimeDiff(i.created))
	if i.description == "" {
		return createdTime
	}
	return fmt.Sprintf("%s • %s", i.description, createdTime)
}
func (i Item) FilterValue() string { return i.title }
func (i Item) IsCompleted() bool   { return i.completed }

type NewTask struct {
	Title       string
	Description string
	Tag         string
}

type Model struct {
	tags          []string
	selectedIndex int
	List          list.Model
	taskData      map[string][]list.Item
	form          *huh.Form
	state         state
	newTask       NewTask
	width         int 
}

func (m *Model) saveTasks() {
	var records []tools.TaskRecord
	for _, items := range m.taskData {
		for _, item := range items {
			task := item.(Item)
			records = append(records, tools.TaskRecord{
				Title:       task.title,
				Description: task.description,
				Completed:   task.completed,
				Tag:         task.tag,
				Created:     task.created,
			})
		}
	}
	_ = tools.Save(records)
}

func InitialModel() *Model {
	taskData := make(map[string][]list.Item)
	tagsMap := make(map[string]bool)

	records, err := tools.Load()
	if err != nil {
		fmt.Println("Error loading tasks from CSV:", err)
		os.Exit(1)
	}

	if len(records) == 0 {
		now := time.Now()
		records = []tools.TaskRecord{
			{Title: "Welcome!", Description: "Press 'a' to add a new task", Created: now, Tag: "Getting Started"},
		}
		tools.Save(records)
	}

	for _, rec := range records {
		item := Item{
			title:       rec.Title,
			description: rec.Description,
			completed:   rec.Completed,
			created:     rec.Created,
			tag:         rec.Tag,
		}
		taskData[rec.Tag] = append(taskData[rec.Tag], item)
		tagsMap[rec.Tag] = true
	}

	var tags []string
	for tag := range tagsMap {
		tags = append(tags, tag)
	}

	currentTag := tags[0]
	l := list.New(taskData[currentTag], handlers.ItemDelegate{}, 0, 0)
	l.Title = currentTag

	l.KeyMap.Quit = key.NewBinding(key.WithKeys("ctrl+c"), key.WithHelp("ctrl+c", "quit"))
	l.AdditionalShortHelpKeys = func() []key.Binding {
		return []key.Binding{
			key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "add task")),
			key.NewBinding(key.WithKeys("t"), key.WithHelp("t", "add tag")),
			key.NewBinding(key.WithKeys("ctrl + d"), key.WithHelp("ctrl + d", "delete tag")),
			key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "toggle complete")),
		}
	}

	return &Model{
		tags:          tags,
		selectedIndex: 0,
		List:          l,
		taskData:      taskData,
		state:         stateList,
	}
}

func (m *Model) Init() tea.Cmd {
	return nil
}

func (m *Model) handleForm(msg tea.Msg) (tea.Model, tea.Cmd) {
	form, cmd := m.form.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		m.form = f
	}

	if m.form.State == huh.StateCompleted {
		switch m.state {
		case stateAddTask:
			newItem := Item{
				title: m.newTask.Title, description: m.newTask.Description, completed: false, created: time.Now(), tag: m.newTask.Tag,
			}
			m.taskData[m.newTask.Tag] = append(m.taskData[m.newTask.Tag], newItem)
			for i, t := range m.tags {
				if t == m.newTask.Tag {
					m.selectedIndex = i
					break
				}
			}
		case stateAddTag:
			newTagName := m.form.GetString("tagName")
			if newTagName != "" {
				m.taskData[newTagName] = []list.Item{}
				m.tags = append(m.tags, newTagName)
				m.selectedIndex = len(m.tags) - 1
			}
		case stateDeleteTag:
			if m.form.GetBool("confirm") {
				tagToDelete := m.tags[m.selectedIndex]
				delete(m.taskData, tagToDelete)
				m.tags = append(m.tags[:m.selectedIndex], m.tags[m.selectedIndex+1:]...)
				if m.selectedIndex >= len(m.tags) {
					m.selectedIndex = len(m.tags) - 1
				}
			}
		}

		m.state = stateList
		m.updateListForTag()
		m.saveTasks()
	} else if m.form.State == huh.StateAborted {
		m.state = stateList
	}

	return m, cmd
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.state > stateList {
		return m.handleForm(msg)
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.List.FilterState() == list.Filtering {
			break
		}
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "a":
			m.state = stateAddTask
			m.newTask = NewTask{}
			m.newTask.Tag = m.tags[m.selectedIndex]
			var tagOptions []huh.Option[string]
			for _, tag := range m.tags {
				tagOptions = append(tagOptions, huh.NewOption(tag, tag))
			}
			m.form = huh.NewForm(
				huh.NewGroup(
					huh.NewNote().Title("Create a New Task"),
					huh.NewInput().Title("Task Name").Placeholder("e.g., Buy groceries").Value(&m.newTask.Title).Validate(func(s string) error {
						if s == "" {
							return fmt.Errorf("title cannot be empty")
						}
						return nil
					}),
					huh.NewText().Title("Details").Placeholder("e.g., Milk, eggs, bread").Value(&m.newTask.Description).Validate(func(s string) error {
						if len(s) > 50 {
							return fmt.Errorf("description cannot be more than 50 characters")
						}
						return nil
					}),
					huh.NewSelect[string]().Title("Tag").Options(tagOptions...).Value(&m.newTask.Tag),
				),
			).WithShowHelp(true).WithWidth(m.width)
			return m, m.form.Init()

		case "t":
			m.state = stateAddTag
			var tagName string
			m.form = huh.NewForm(
				huh.NewGroup(
					huh.NewInput().
						Key("tagName").
						Title("New Tag Name").
						Value(&tagName).
						Validate(func(s string) error {
							if s == "" {
								return fmt.Errorf("tag name cannot be empty")
							}
							for _, t := range m.tags {
								if t == s {
									return fmt.Errorf("tag already exists")
								}
							}
							return nil
						}),
				),
			).WithShowHelp(true).WithWidth(m.width)
			return m, m.form.Init()

		case "ctrl+d":
			if len(m.tags) <= 1 {
				return m, nil
			}
			tagToDelete := m.tags[m.selectedIndex]
			m.state = stateDeleteTag
			var confirm bool
			m.form = huh.NewForm(
				huh.NewGroup(
					huh.NewConfirm().
						Key("confirm").
						Title(fmt.Sprintf("Delete tag '%s' and all its tasks?", tagToDelete)).
						Affirmative("Yes!").
						Negative("No.").
						Value(&confirm),
				),
			).WithShowHelp(true).WithWidth(m.width)
			return m, m.form.Init()

		case "enter":
			selectedItem, ok := m.List.SelectedItem().(Item)
			if !ok {
				return m, nil
			}
			selectedItem.completed = !selectedItem.completed
			tag := m.tags[m.selectedIndex]
			for i, item := range m.taskData[tag] {
				listItem, ok := item.(Item)
				if ok && listItem.title == selectedItem.title && listItem.description == selectedItem.description {
					m.taskData[tag][i] = selectedItem
					break
				}
			}
			cmd := m.List.SetItem(m.List.Index(), selectedItem)
			m.saveTasks()
			return m, cmd
		case "left", "h":
			if m.selectedIndex > 0 {
				m.selectedIndex--
				m.updateListForTag()
			}
		case "right", "l":
			if m.selectedIndex < len(m.tags)-1 {
				m.selectedIndex++
				m.updateListForTag()
			}
		}
	case tea.WindowSizeMsg:
		h, v := docStyle.GetFrameSize()
		m.List.SetSize(msg.Width-h, msg.Height-v)
		m.width = msg.Width - h
	}

	var cmd tea.Cmd
	m.List, cmd = m.List.Update(msg)
	return m, cmd
}

func (m *Model) updateListForTag() {
	if m.selectedIndex >= len(m.tags) {
		if len(m.tags) > 0 {
			m.selectedIndex = len(m.tags) - 1
		} else {
			m.List.SetItems([]list.Item{})
			m.List.Title = "No Tags"
			return
		}
	}
	tag := m.tags[m.selectedIndex]
	m.List.SetItems(m.taskData[tag])
	m.List.Title = tag
}

func (m *Model) View() string {
	if m.state > stateList {
		return docStyle.Render(m.form.View())
	}

	var b strings.Builder
	for i, tag := range m.tags {
		if i == m.selectedIndex {
			fmt.Fprintf(&b, "[ %s ] ", tag)
		} else {
			fmt.Fprintf(&b, "  %s   ", tag)
		}
	}
	b.WriteString("\n\n")
	b.WriteString(docStyle.Render(m.List.View()))
	return b.String()
}
