# Bloodhound

Bloodhound is a simple and efficient tool written in Go for searching a file within a directory tree. It uses concurrency with goroutines and channels to speed up the search process.

## Features

- Concurrent directory traversal using multiple worker goroutines.
- Case-insensitive file name search.
- Handles large directory trees efficiently.

## Requirements

- Go 1.18 or later

## Installation

Clone the repository:

```bash
git clone https://github.com/tuo-username/bloodhound.git
cd bloodhound
```

## build the executable

```bash
go build -o bloodhound main.go
```

## Usage

```bash
./bloodhound <start_path> <file_name>
```

Example:

```bash
./bloodhound c:/Users/Matteo/Desktop/projects/Bloodhound test.txt
```

## License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.
