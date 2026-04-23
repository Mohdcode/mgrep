# mgrep

Concurrent recursive file search tool written in Go.

## Usage

./mgrep <pattern> <directory>

## Example

./mgrep hello .

Searches all files recursively in current directory for "hello".
Prints filename, line number, and matching line.

## How it works

Uses a worker pool of 4 goroutines with fan out fan in pattern.
Context cancellation for clean shutdown.
Buffered channels for performance.

## Install

git clone https://github.com/Mohdcode/mgrep
cd mgrep
go build