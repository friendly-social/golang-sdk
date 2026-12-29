# Friendly Go SDK
This is the official Go SDK for interacting with Friendly API.

## Installation 
```bash
go get git.getfriend.ly/golang-sdk@latest
```

## Quick Start
All API interactions are done through `sdk.Client` struct. For example:
```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	sdk "git.getfriend.ly/golang-sdk"
)

func main() {
	client := sdk.NewClient()
	ctx := context.Background()

	// you obviously need to handle all these errors but i won't put a wall of if's in the README.md
	nickname, _ := sdk.NewNickname("atennop")
	description, _ := sdk.NewUserDescription("the author of this SDK")
	socialLink, _ := sdk.NewSocialLink("https://github.com/Atennop1")

	interest1, _ := sdk.NewInterest("programming")
	interest2, _ := sdk.NewInterest("learning")
	interests, _ := sdk.NewInterests(interest1, interest2)

	file, _ := os.Open("photo.png")
	info, _ := file.Stat()
	avatar, _ := client.PreuploadFile(ctx, file.Name(), file, info.Size())
	_ = file.Close()

	auth, err := client.Register(ctx, nickname, description, interests, &avatar, &socialLink)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Leaked Data:\nID: %d\nToken: %s\nAccessHash: %s\n", auth.ID.Value(), auth.Token.Value(), auth.AccessHash.Value())
}
```

## Features
- Lightweight wrapper around plain `net/http`
- Streaming file uploads and downloads
- Context-aware requests
- Strongly typed primitives with sentinel validation errors
- Structured `APIError` responses for API failures
- 100% test coverage

## Contributing
PRs are welcome! Please ensure that your code works and is covered with (hopefully) passing tests, and your changes will be merged :)
