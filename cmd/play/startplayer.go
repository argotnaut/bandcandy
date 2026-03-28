package play

import (
	"bandcandy/bandcandy/core"
	"fmt"
	"net"
	"net/rpc"

	"github.com/spf13/cobra"
)

/*
An object that holds the resources for an audio player RPC server.
Using this object allows the 'kill-player' command to quit the
server process while only having access to it through a client
connection
*/
type AudioPlayerServer struct {
	Listener net.Listener // The listener for the server to use in its Accept function
	Server   *rpc.Server  // The server with which to respond to RPC requests
}

/*
Returns an AudioPlayerServer using the given listener and a new server
*/
func NewAudioPlayerServer(listener net.Listener) *AudioPlayerServer {
	output := AudioPlayerServer{
		Listener: listener,
		Server:   rpc.NewServer(),
	}
	return &output
}

/*
(RPC function) Quits the AudioPlayerServer's RPC server
*/
func (aps *AudioPlayerServer) Quit(args *core.Empty, output *core.Empty) error {
	aps.Listener.Close()
	return nil
}

/*
Handles RPC requests to the AudioPlayerServer's server
*/
func (aps *AudioPlayerServer) Accept() error {
	for {
		conn, err := aps.Listener.Accept()
		if err != nil {
			return fmt.Errorf("error accepting on AudioPlayerServer's listener: %s", err.Error())
		}
		go aps.Server.ServeConn(conn)
	}
}

/*
Creates a new RPC sever for the given player object and handles its requests
*/
func ListenForRPCWithPlayer(player *Player) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", PLAYER_SERVER_PORT))
	if err != nil {
		fmt.Println("Error listening:", err)
		return
	}
	defer listener.Close()
	fmt.Printf("Server is listening on port %d...\n", PLAYER_SERVER_PORT)
	audioPlayerServer := NewAudioPlayerServer(listener)
	audioPlayerServer.Server.Register(audioPlayerServer)
	audioPlayerServer.Server.Register(player)
	audioPlayerServer.Accept()
}

func InitStartPlayerCommand() *cobra.Command {
	startPlayerCmd := &cobra.Command{
		Use:   "start-player",
		Short: "Start the audio player server process",
		Run: func(cmd *cobra.Command, args []string) {
			player := Player{}
			ListenForRPCWithPlayer(&player)
		},
	}

	return startPlayerCmd
}
