package play

import (
	"bandcandy/bandcandy/core"
	"fmt"
	"net/rpc"
	"time"

	con "github.com/argotnaut/vanitea/container"
	sb "github.com/argotnaut/vanitea/seekbar"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

/*
The TUI component that handles the audio player and seekbar
*/
type PlayerComponent struct {
	SeekBar      sb.SeekBar
	UpdatePlayer func() error
	size         tea.WindowSizeMsg
}

/*
Initializes a PlayerComponent
*/
func NewPlayerComponent(player *Player) (output PlayerComponent) {
	if player == nil {
		return output
	}
	getCurrentPosition := func() time.Duration { return (*player).audioPlayer.Position() }
	getTotalDuration := func() time.Duration { return (*player).total }
	playPause := func() {
		if (*player).audioPlayer.IsPlaying() {
			(*player).audioPlayer.Pause()
		} else {
			(*player).audioPlayer.Play()
		}
	}
	seek := func(t time.Duration) {
		(*player).audioPlayer.SetPosition(
			max(0, min(t, getTotalDuration())),
		)
	}
	rewind := func() { (*player).audioPlayer.SetPosition(0) }
	stop := func() {
		(*player).audioPlayer.SetPosition(getTotalDuration())
		(*player).audioPlayer.Pause()
	}
	output.SeekBar = sb.NewSeekBar(
		getTotalDuration,
		getCurrentPosition,
	)
	output.SeekBar.PlayPause = playPause
	output.SeekBar.SetPosition = seek
	output.SeekBar.Rewind = rewind
	output.SeekBar.Stop = stop
	output.UpdatePlayer = func() error {
		return (*player).Update()
	}
	return
}

/*
Initializes a PlayerComponent who's seekbar functions make
RPC calls with the given client connection
*/
func NewRPCPlayerComponent(client *rpc.Client) (output PlayerComponent, err error) {
	getCurrentPosition := func() time.Duration {
		var reply GetCurrentReply
		err := client.Call("Player.GetCurrentTime", &core.Empty{}, &reply)
		if err != nil {
			panic(fmt.Errorf("error calling Player.GetCurrentTime: %e", err))
		}
		return time.Duration(reply)
	}
	getTotalDuration := func() time.Duration {
		var reply GetTotalReply
		err := client.Call("Player.GetTotalTime", &core.Empty{}, &reply)
		if err != nil {
			panic(fmt.Errorf("error calling Player.GetTotalTime: %e", err))
		}
		return time.Duration(reply)
	}
	playPause := func() {
		err := client.Call("Player.PlayPause", &core.Empty{}, &core.Empty{})
		if err != nil {
			panic(fmt.Errorf("error calling Player.PlayPause: %e", err))
		}
	}
	seek := func(t time.Duration) {
		seekArgs := SeekArgs{
			SeekToTime: t,
		}
		err := client.Call("Player.Seek", &seekArgs, &core.Empty{})
		if err != nil {
			panic(fmt.Errorf("error calling Player.Seek: %e", err))
		}
	}
	rewind := func() {
		err := client.Call("Player.Rewind", &core.Empty{}, &core.Empty{})
		if err != nil {
			panic(fmt.Errorf("error calling Player.Rewind: %e", err))
		}
	}
	stop := func() {
		err := client.Call("Player.Stop", &core.Empty{}, &core.Empty{})
		if err != nil {
			panic(fmt.Errorf("error calling Player.Stop: %e", err))
		}
	}
	update := func() error {
		err := client.Call("Player.UpdatePlayer", &core.Empty{}, &core.Empty{})
		if err != nil {
			return fmt.Errorf("error calling Player.UpdatePlayer: %e", err)
		}
		return nil
	}
	output.SeekBar = sb.NewSeekBar(
		getTotalDuration,
		getCurrentPosition,
	)
	output.SeekBar.PlayPause = playPause
	output.SeekBar.SetPosition = seek
	output.SeekBar.Rewind = rewind
	output.SeekBar.Stop = stop
	output.UpdatePlayer = update
	return output, err
}

func (m PlayerComponent) GetActions() (output []con.Action) {
	// Add play/pause action
	playPauseFunction := func(c *con.Component) {
		m.SeekBar.PlayPause()
	}
	output = append(output, con.NewDefaultAction(
		"play/pause",
		"change the play state of the audio player",
		"p",
		nil,
		playPauseFunction,
		playPauseFunction,
	))
	// Add forward action
	forwardFunction := func(c *con.Component) {
		m.SeekBar.SetPosition(m.SeekBar.CurrentTime() + m.SeekBar.ForwardInterval)
	}
	undoForwardFunction := func(c *con.Component) {
		m.SeekBar.SetPosition(m.SeekBar.CurrentTime() - m.SeekBar.ForwardInterval)
	}
	output = append(output, con.NewDefaultAction(
		"forward",
		"Move the player head forward in the audio file",
		"f",
		nil,
		forwardFunction,
		undoForwardFunction,
	))
	// Add backward action
	backwardFunction := func(c *con.Component) {
		m.SeekBar.SetPosition(m.SeekBar.CurrentTime() - m.SeekBar.BackwardInterval)
	}
	undoBackwardFunction := func(c *con.Component) {
		m.SeekBar.SetPosition(m.SeekBar.CurrentTime() + m.SeekBar.BackwardInterval)
	}
	output = append(output, con.NewDefaultAction(
		"backward",
		"Move the player head backward in the audio file",
		"b",
		nil,
		backwardFunction,
		undoBackwardFunction,
	))

	return output
}

/*
A tea.Msg used to update the audio player
*/
type tickMsg time.Time

/*
Returns a tickMsg which repeats every 6th of a second as a tea.Cmd
*/
func tickCmd() tea.Cmd {
	return tea.Tick(time.Second/6, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (p PlayerComponent) Init() tea.Cmd {
	return tickCmd() // Initialize with tickCmd() to update the audio player's position
}

func (p PlayerComponent) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmds := []tea.Cmd{tickCmd()}
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return p, tea.Quit
		}
	case tea.WindowSizeMsg:
		p.size = msg
	}
	if _, ok := msg.(tickMsg); ok {
		p.UpdatePlayer()
	}
	newSeekBar, newCmd := p.SeekBar.Update(msg)
	p.SeekBar, _ = newSeekBar.(sb.SeekBar)
	cmds = append(cmds, newCmd)

	return p, tea.Batch(cmds...)
}

func (p PlayerComponent) View() string {
	return lipgloss.Place(
		p.size.Width,
		p.size.Height,
		lipgloss.Center,
		lipgloss.Center,
		p.SeekBar.View(),
	)
}
