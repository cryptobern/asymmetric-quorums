coverage.html: coverage.profile
	go tool cover -html=coverage.profile -o coverage.html

# Use all contents of pkg subdirectory as dependency, to ensure a rebuild if
# there's a new file, a file was removed, or a file changed.
coverage.profile: $(shell find pkg)
	gotestsum -- -race -coverprofile=coverage.profile ./...
