# gotodo

A simple command-line todo list manager written in Go. Tasks are persisted locally in a `tasks.json` file.

## Installation

```bash
git clone https://github.com/SolieSoftware/gotodo
cd gotodo
go build -o gotodo .
```

## Usage

```
gotodo <command> [arguments]
```

### Commands

| Command | Description |
|---|---|
| `add <description>` | Add a new task |
| `list` | List all tasks |
| `complete <id>` | Mark a task as complete |
| `delete <id>` | Delete a task |

### Examples

```bash
# Add a task
gotodo add "Buy groceries"

# List all tasks
gotodo list

# Mark task 1 as complete
gotodo complete 1

# Delete task 2
gotodo delete 2
```

## Data Storage

Tasks are stored in `tasks.json` in the current working directory. The file is created automatically on first use.

## Requirements

- Go 1.22.2 or later
