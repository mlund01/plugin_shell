package main

// Executor abstracts how shell commands are run.
// Implementations: local, SSH, Docker.
type Executor interface {
	Exec(command string, timeout int) (string, error)
	Close() error
}
