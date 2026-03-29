package image

import (
	"log"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Dimensions struct {
	width  int
	height int
}

type ImageViewModel struct {
	imageURL          string
	scaleDivisor      *int
	imageBytes        []byte
	stringifiedImage  string
	currentDimensions Dimensions
}

func GetImageViewModel(imageURL string, scaleDivisor *int) ImageViewModel {
	model := ImageViewModel{
		imageURL:     imageURL,
		scaleDivisor: scaleDivisor,
	}
	var err error
	model.imageBytes, err = GetImageBytesFromURL(model.imageURL)
	if err != nil {
		log.Fatalf("error getting the image bytes from the URL: %s - %v", model.imageURL, err)
	}
	model.stringifiedImage = GetScaledImage(model.imageBytes, model.scaleDivisor)
	model.currentDimensions = model.GetRenderedDimensions(nil)
	return model
}

func (m ImageViewModel) GetRenderedDimensions(divisor *int) Dimensions {
	fullImage := GetScaledImage(m.imageBytes, divisor) // if divisor is nil, the image will default to full scale
	imageLines := strings.Split(fullImage, "\n")
	// DEBUG:
	// for i := range len(imageLines) {
	// 	imageLines[i] = core.StripANSI(imageLines[i])
	// }
	if len(imageLines) < 1 {
		return Dimensions{
			width:  0,
			height: 0,
		}
	} else {
		return Dimensions{
			width:  lipgloss.Width(imageLines[0]),
			height: len(imageLines),
		}
	}
}

func (m *ImageViewModel) RerenderImage() {
	fullDimensions := m.GetRenderedDimensions(nil)
	// Check if the desired or actual width/height is 0
	targetDimensionIsZero := m.currentDimensions.height < 1 || m.currentDimensions.width < 1
	fullDimensionIsZero := fullDimensions.height < 1 || fullDimensions.width < 1
	if targetDimensionIsZero || fullDimensionIsZero {
		m.stringifiedImage = ""
		return
	}

	widthHasChanged := m.currentDimensions.width < fullDimensions.width
	heightHasChanged := m.currentDimensions.height < fullDimensions.height
	if widthHasChanged || heightHasChanged {
		smallestRatio := min(
			// NOTE: The order of divisor and dividend here is important because
			// GetImage() uses a scale divisor instead of a scale factor
			fullDimensions.width/m.currentDimensions.width,
			fullDimensions.height/m.currentDimensions.height,
		)
		// fmt.Printf("fullheight: %d\nfullwidth: %d\ncurrentheight: %d\ncurrentwidth: %d", fullDimensions.height, fullDimensions.width, m.currentDimensions.height, m.currentDimensions.width)
		m.stringifiedImage = GetScaledImage(m.imageBytes, &smallestRatio)
	}
}

func (m ImageViewModel) Init() tea.Cmd {
	return nil
}

func (m ImageViewModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.currentDimensions = Dimensions{
			width:  min(m.currentDimensions.width, msg.Width),
			height: min(m.currentDimensions.height, msg.Height),
		}
		m.RerenderImage()

	}
	return m, nil
}

func (m ImageViewModel) View() string {
	return m.stringifiedImage
}
