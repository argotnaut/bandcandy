package play

import (
	"bandcandy/bandcandy/core"
	"bytes"
	"fmt"
	_ "image/png"
	"io"
	"log"
	"net"
	"net/rpc"
	"os/exec"
	"time"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/mp3"
	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
	raudio "github.com/hajimehoshi/ebiten/v2/examples/resources/audio"
)

type AudioFileType int

const (
	WAV_FILE_TYPE AudioFileType = iota
	MP3_FILE_TYPE
	AUDIO_PLAYER_INITIAL_VOLUME = 128
	PLAYER_SERVER_PORT          = 7171
	PLAYER_SERVER_HOST          = "localhost"
	CONNECTION_RETRIES          = 3
)

/*
Manages an audio player, keeping track of its play state, position, and duration
*/
type Player struct {
	// The state of the audio player
	audioContext *audio.Context
	// The audio player being used to play the stream
	audioPlayer *audio.Player
	// The current position in the audio stream (in time)
	current time.Duration
	// The total duration of the audio stream (in time)
	total time.Duration
	// Audio stream bytes
	seBytes []byte
	// Audio stream channel
	seCh chan []byte
	// Volume of the audio player
	volume int
	// The type of audio file being played (mp3, wav, etc.)
	audioFileType AudioFileType
}

/*
Initializes a new Player with default values
*/
func NewPlayer(audioContext *audio.Context, audioFileType AudioFileType, file []byte) (*Player, error) {
	type audioStream interface {
		io.ReadSeeker
		Length() int64
	}

	// bytesPerSample is the byte size for one sample (8 [bytes] = 2 [channels] * 4 [bytes] (32bit float)).
	const bytesPerSample = 8
	var stream audioStream

	switch audioFileType {
	case WAV_FILE_TYPE:
		var err error
		stream, err = vorbis.DecodeF32(bytes.NewReader(file))
		if err != nil {
			return nil, err
		}
	case MP3_FILE_TYPE:
		var err error
		stream, err = mp3.DecodeF32(bytes.NewReader(file))
		if err != nil {
			return nil, err
		}
	default:
		panic(fmt.Errorf("file type was neither MP3 nor Wav"))
	}
	audioPlayer, err := audioContext.NewPlayerF32(stream)
	if err != nil {
		return nil, err
	}
	samplesInStream := float64(stream.Length()) / float64(bytesPerSample)
	secondsInStream := samplesInStream / float64(audioContext.SampleRate())
	player := &Player{
		audioContext:  audioContext,
		audioPlayer:   audioPlayer,
		total:         time.Duration(secondsInStream) * time.Second,
		volume:        AUDIO_PLAYER_INITIAL_VOLUME,
		seCh:          make(chan []byte),
		audioFileType: audioFileType,
	}
	if player.total == 0 {
		player.total = 1
	}

	player.audioPlayer.Play()
	go func() {
		s, err := wav.DecodeF32(bytes.NewReader(raudio.Jab_wav))
		if err != nil {
			log.Fatal(err)
			return
		}
		b, err := io.ReadAll(s)
		if err != nil {
			log.Fatal(err)
			return
		}
		player.seCh <- b
	}()
	return player, nil
}

type SetAudioArgs struct {
	AudioFileType AudioFileType // The audio file's type (WAV_FILE_TYPE or MP3_FILE_TYPE)
	File          []byte        // The bytes in the audio file
}

/*
(RPC call) Sets the audio player's current audio file
*/
func (player *Player) SetAudio(args *SetAudioArgs, reply *core.Empty) error {
	if args == nil {
		return fmt.Errorf("error setting player audio: argument was nil")
	}

	if player.audioPlayer != nil {
		player.audioPlayer.Pause()
	}

	type audioStream interface {
		io.ReadSeeker
		Length() int64
	}

	// bytesPerSample is the byte size for one sample (8 [bytes] = 2 [channels] * 4 [bytes] (32bit float)).
	const bytesPerSample = 8
	var stream audioStream

	switch args.AudioFileType {
	case WAV_FILE_TYPE:
		var err error
		stream, err = vorbis.DecodeF32(bytes.NewReader(args.File))
		if err != nil {
			return err
		}
	case MP3_FILE_TYPE:
		var err error
		stream, err = mp3.DecodeF32(bytes.NewReader(args.File))
		if err != nil {
			return err
		}
	default:
		panic(fmt.Errorf("file type was neither MP3 nor Wav"))
	}

	audioContext := player.audioContext
	if player.audioContext == nil {
		audioContext = audio.NewContext(44100)
	}
	audioPlayer, err := audioContext.NewPlayerF32(stream)
	if err != nil {
		return err
	}
	samplesInStream := float64(stream.Length()) / float64(bytesPerSample)
	secondsInStream := samplesInStream / float64(audioContext.SampleRate())

	player.audioContext = audioContext
	player.audioPlayer = audioPlayer
	player.total = time.Duration(secondsInStream) * time.Second
	player.volume = AUDIO_PLAYER_INITIAL_VOLUME
	player.seCh = make(chan []byte)
	player.audioFileType = args.AudioFileType

	if player.total == 0 {
		player.total = 1
	}

	player.audioPlayer.Play()
	go func() {
		s, err := wav.DecodeF32(bytes.NewReader(raudio.Jab_wav))
		if err != nil {
			log.Fatal(err)
			return
		}
		b, err := io.ReadAll(s)
		if err != nil {
			log.Fatal(err)
			return
		}
		player.seCh <- b
	}()
	return nil
}

/*
Returns the current position of the audio player
*/
func (p Player) GetCurrent() time.Duration {
	return p.current
}

type GetCurrentReply time.Duration

/*
(RPC call) Returns the current position of the audio player in the audio file
*/
func (player *Player) GetCurrentTime(input *core.Empty, reply *GetCurrentReply) (err error) {
	currentTime := player.GetCurrent()
	*reply = GetCurrentReply(currentTime)
	return nil
}

/*
Returns the total duration of the audio player
*/
func (p Player) GetTotal() time.Duration {
	return p.total
}

type GetTotalReply time.Duration

/*
(RPC call) Returns the current position of the audio player in the audio file
*/
func (player *Player) GetTotalTime(args *core.Empty, reply *GetTotalReply) (err error) {
	totalTime := player.GetTotal()
	*reply = GetTotalReply(totalTime)
	return nil
}

func (player *Player) playPause() {
	if player.audioPlayer.IsPlaying() {
		player.audioPlayer.Pause()
	} else {
		player.audioPlayer.Play()
	}
}

/*
(RPC call) Toggles the play state of the audio player
*/
func (player *Player) PlayPause(args *core.Empty, reply *core.Empty) error {
	player.playPause()
	return nil
}

func (player *Player) seek(t time.Duration) {
	player.audioPlayer.SetPosition(
		max(0, min(t, player.GetTotal())),
	)
}

type SeekArgs struct {
	SeekToTime time.Duration
}

/*
(RPC call) Seeks the audio player to the time given by SeekArgs
*/
func (player *Player) Seek(args *SeekArgs, reply *core.Empty) (err error) {
	if args == nil {
		return fmt.Errorf("error seeking through RPC: args were nil")
	}
	player.seek(args.SeekToTime)
	return nil
}

func (player *Player) rewind() {
	player.audioPlayer.SetPosition(0)
}

/*
(RPC call) Seeks the audio player to the beginning
*/
func (player *Player) Rewind(args *core.Empty, reply *core.Empty) (err error) {
	if args == nil {
		return fmt.Errorf("error rewinding through RPC: args were nil")
	}
	player.rewind()
	return nil
}

func (player *Player) stop() {
	player.audioPlayer.SetPosition(player.GetTotal())
	player.audioPlayer.Pause()
}

/*
(RPC call) Seeks the audio player to the end
*/
func (player *Player) Stop(args *core.Empty, reply *core.Empty) (err error) {
	if args == nil {
		return fmt.Errorf("error stopping through RPC: args were nil")
	}
	player.stop()
	return nil
}

/*
Close the audio stream
*/
func (p *Player) Close() error {
	return p.audioPlayer.Close()
}

/*
Continue playing the audio stream and update the current play position
*/
func (p *Player) Update() error {
	select {
	case p.seBytes = <-p.seCh:
		close(p.seCh)
		p.seCh = nil
	default:
	}

	if p.audioPlayer.IsPlaying() {
		p.current = p.audioPlayer.Position()
	}

	return nil
}

/*
(RPC call) Calls the audio player's Update function
*/
func (player *Player) UpdatePlayer(args *core.Empty, reply *core.Empty) (err error) {
	if args == nil {
		return fmt.Errorf("error updating through RPC: args were nil")
	}
	return player.Update()
}

/*
Starts the RPC server if it isn't already running, then returns a client connection to it
*/
func GetPlayerConnection() (*rpc.Client, error) {
	dial := func() (*rpc.Client, error) {
		return rpc.Dial("tcp", fmt.Sprintf("%s:%d", PLAYER_SERVER_HOST, PLAYER_SERVER_PORT))
	}
	client, err := dial()
	for i := 0; i < CONNECTION_RETRIES; i++ {
		if err == nil {
			break
		}
		if _, isOpErr := err.(*net.OpError); !isOpErr {
			break
		}
		serverCmd := exec.Command(core.APP, InitPlayerCommand().Use, InitStartPlayerCommand().Use)
		err = serverCmd.Start()
		fmt.Printf("Started audio player server process on pid: %d\n", serverCmd.Process.Pid)
		if err != nil {
			panic(err)
		}
		time.Sleep(time.Second)
		client, err = dial()
	}
	return client, err
}
