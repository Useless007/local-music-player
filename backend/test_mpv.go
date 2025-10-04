//go:build mpvtest

package main

import (
"fmt"
"lan-music-player/services"
)

func main() {
mpv := services.NewMPVService("./test_socket")
err := mpv.Start()
if err != nil {
fmt.Printf("Error starting mpv: %v\n", err)
} else {
fmt.Println("MPV started successfully")
mpv.Stop()
}
}
