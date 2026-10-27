package download

import (
	album "bandcandy/bandcandy/cmd/album"
	"bandcandy/bandcandy/core"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/bogem/id3v2"
	"github.com/spf13/cobra"
)

func InitDownloadCommand() *cobra.Command {
	downloadCmd := &cobra.Command{
		Use:   "download",
		Short: "Download and tag the tracks from a track/album page",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			tralbumURL := args[0]
			resp, err := core.GetBytesFromURL(tralbumURL)
			if err != nil {
				panic(err)
			}
			tralbumInfo, err := album.GetTralbumFromResponse(resp)
			if err != nil {
				panic(err)
			}
			for _, trackinfo := range tralbumInfo.Trackinfo {
				trackFileURL, err := trackinfo.GetFileLink()
				if err != nil {
					panic(err)
				}
				fmt.Printf("Downloading '%s' from %s\n", trackinfo.Title, trackFileURL)
				audioBytes, err := core.GetBytesFromURL(trackFileURL)
				if err != nil {
					panic(fmt.Errorf("error getting audio from url '%s': %e", trackFileURL, err))
				}
				outputFileName := fmt.Sprintf("%s.mp3", trackinfo.Title)
				fmt.Printf("\tWriting to file %s\n", outputFileName)
				outputFile, err := os.Create(outputFileName)
				if err != nil {
					panic(err)
				}
				_, err = outputFile.Write(audioBytes)
				if err != nil {
					panic(fmt.Errorf("error writing to file %s: %e", outputFileName, err))
				}
				outputFile.Close()
				// Write ID3 tags to the downloaded file
				tag, err := id3v2.Open(outputFileName, id3v2.Options{Parse: true})
				if err != nil {
					log.Fatal("Error while opening mp3 file: ", err)
				}
				defer tag.Close()
				tag.SetArtist(tralbumInfo.Artist)
				tag.SetTitle(trackinfo.Title)
				tag.SetAlbum(tralbumInfo.Current.Title)
				tag.AddTextFrame(
					tag.CommonID("Track number/Position in set"),
					tag.DefaultEncoding(),
					fmt.Sprint(trackinfo.TrackNum),
				)
				imageBytes, err := core.GetBytesFromURL(tralbumInfo.ArtURL)
				if err != nil {
					panic(fmt.Errorf("error getting album art for '%s': %e", trackinfo.Title, err))
				}
				mimeType := "image/jpeg"
				if strings.Contains(tralbumInfo.ArtURL, ".png") {
					mimeType = "image/png"
				}
				albumArtFrame := id3v2.PictureFrame{
					Encoding:    id3v2.EncodingUTF8,
					MimeType:    mimeType,
					PictureType: id3v2.PTFrontCover,
					Description: "Front cover",
					Picture:     imageBytes,
				}
				tag.AddAttachedPicture(albumArtFrame)
				if err = tag.Save(); err != nil {
					log.Fatal("Error while saving a tag: ", err)
				}
				
				tag.WriteTo(outputFile)
			}
		},
	}

	return downloadCmd
}
