# CLITODO

The classic project. I spent 2 days building ts to learn GO.

**CLITODO** is the unnecessarily complex to-do list. Built with Go and the magical [Charmbracelet](https://charm.sh/) libraries, it's a TODO app, in your terminal.

---
## Features

- **Keyboard First:** no mouse
- **Persistent Data:** no DB, only CSV
- **Task Tagging:** Why have one list when you can have *many*?
- **Relative Timestamps:** using timediff
- **Responsive Design:** Resizes to fit your terminal.

![CLITODO](https://github.com/user-attachments/assets/41c5fa5e-1e8e-4d2e-b0ba-427cf2489edf)

---
## Installation & Usage

To get started, make sure you have **Go** installed on your system.

1.  **Clone the repository:**
    ```sh
    git clone [https://github.com/ONESHO1/CLITODO.git](https://github.com/ONESHO1/CLITODO.git)
    cd CLITODO
    ```

2.  **Install dependencies:**
    This command will automagically find and download all the necessary libraries.
    ```sh
    go mod tidy
    ```

3.  **Run the application:**
    ```sh
    go run .\cmd
    ```

---
## Keybindings

This app is controlled by your keyboard. Here are the commands:

| Key         | Action            |
| :---------- | :---------------- |
| **↑ / k** | Move Up           |
| **↓ / j** | Move Down         |
| **← / h** | Previous Tag      |
| **→ / l** | Next Tag          |
| **a** | Add Task          |
| **t** | Add Tag           |
| **enter** | Toggle Complete   |
| **/** | Filter Tasks      |
| **ctrl+d** | Delete Tag        |
| **ctrl+c** | Quit              |

---
## 🔧 Built With

* [Go](https://go.dev/)
* [Bubble Tea](https://github.com/charmbracelet/bubbletea) 
* [Lipgloss](https://github.com/charmbracelet/lipgloss) 
* [Bubbles](https://github.com/charmbracelet/bubbles) 
* [Huh?](https://github.com/charmbracelet/huh) 

---

## TODO:

There are still some stupid bugs, I'll fix it when I get arround to it. Please lmk if you find anything.

---
## 🤨
