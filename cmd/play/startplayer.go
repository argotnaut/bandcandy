package play

import (
	"bandcandy/bandcandy/core"
	"fmt"
	"net"
	"net/rpc"

	"github.com/spf13/cobra"
)

type AudioPlayerServer struct {
	Listener net.Listener
	Server   *rpc.Server
}

func NewAudioPlayerServer(listener net.Listener) *AudioPlayerServer {
	output := AudioPlayerServer{
		Listener: listener,
		Server:   rpc.NewServer(),
	}
	return &output
}

func (aps *AudioPlayerServer) Quit(args *core.Empty, output *core.Empty) error {
	aps.Listener.Close()
	return nil
}

func (aps *AudioPlayerServer) Accept() error {
	for {
		conn, err := aps.Listener.Accept()
		if err != nil {
			return fmt.Errorf("error accepting on AudioPlayerServer's listener: %s", err.Error())
		}
		go aps.Server.ServeConn(conn)
	}
}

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
