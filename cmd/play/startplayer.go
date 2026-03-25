package play

import (
	"fmt"
	"net"
	"net/rpc"
	"os"

	"github.com/spf13/cobra"
)

const (
	PLAYER_SERVER_PORT = 4509
	PLAYER_SERVER_HOST = "localhost"
)

type MockPlayer struct {
	playing  bool
	songName string
}

type PlayPauseReply bool
type SetSongNameReply string
type GetSongNameReply string

func (p *MockPlayer) PlayPause(reply *PlayPauseReply) error {
	p.playing = !p.playing
	*reply = PlayPauseReply(p.playing)
	fmt.Fprintf(os.Stderr, "Play state is now %t\n", p.playing)
	return nil
}

func (p *MockPlayer) SetSongName(newName string, reply *SetSongNameReply) error {
	p.songName = newName
	*reply = SetSongNameReply(p.songName)
	fmt.Fprintf(os.Stderr, "Song name is now %s\n", p.songName)
	return nil
}

func (p *MockPlayer) GetSongName(reply *GetSongNameReply) error {
	*reply = GetSongNameReply(p.songName)
	fmt.Fprintf(os.Stderr, "Song name is %s\n", p.songName)
	return nil
}

func InitStartPlayerCommand() *cobra.Command {
	startPlayerCmd := &cobra.Command{
		Use:   "start-player",
		Short: "Start the audio player server process",
		Run: func(cmd *cobra.Command, args []string) {
			player := MockPlayer{
				playing:  false,
				songName: "blank",
			}
			rpc.Register(&player) // Register the Calculator service

			listener, err := net.Listen("tcp", fmt.Sprintf(":%d", PLAYER_SERVER_PORT)) // Listen on port 4509
			if err != nil {
				fmt.Println("Error listening:", err)
				return
			}
			defer listener.Close()

			fmt.Printf("Server is listening on port %d with...", PLAYER_SERVER_PORT)
			rpc.Accept(listener) // Accept incoming RPC connections
		},
	}

	return startPlayerCmd
}
