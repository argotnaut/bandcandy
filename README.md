# bandcandy
This is a command line tool, written in Go, for using the music streaming and commerce site
[bandcamp](https://bandcamp.com). It allows users to search for albums, artists, and tracks
as they would through the bandcamp searchbar, or through the "discover" page, as well as
browsing an artist/album/label page. It can be used to stream audio from bandcamp pages with a
persistent audio player process that runs in the background, allowing the user to play audio
while using the command line for other tasks. It also has a TUI implemented using [bubbletea](https://github.com/charmbracelet/bubbletea)
and [vanitea](https://github.com/argotnaut/vanitea). It can be built for multiple platforms
using Go and installs with completions in one simple command.

<img width="1080" height="604" alt="bandcandy-demo-trimmed" src="https://github.com/user-attachments/assets/c99699ff-750a-4a80-9c7d-8f30be10eaf0" />


# Install
Clone the repo and enter the directory
```bash
git clone https://github.com/argotnaut/bandcandy.git
cd bandcandy
```
Build for your platform using Go
```bash
go build .
```
Install the binary and its completions using the built-in command
```bash
./bandcandy --install
```
Run the version command to check everything is working
```bash
bandcandy -v
```


# Usage
You can get a command list and usage information for each command using the `help` command or
the `-h` flag with the binary itself:
```
$ bandcandy -h
Usage:
  bandcandy [flags]
  bandcandy [command]

Available Commands:
  album       Read album page
  band        Read band page
  completion  Generate the autocompletion script for the specified shell
  discover    Search the discovery page
  download    Download and tag the tracks from a track/album page
  help        Help about any command
  kill-player Kill the audio player server process
  player      view and manage the state of the audio player
  search      Search for bands, albums, and tracks
  tags        Manage tags

Flags:
  -h, --help        help for bandcandy
      --install     Installs this binary on the current system
      --uninstall   Uninstalls this binary from the current system
  -v, --version     Prints the current version

Use "bandcandy [command] --help" for more information about a command.
```


The general workflow for playing music for a certain artist looks something like this:
1. Search for the artist using the `bandcandy search` command:
```bash
bandcandy search --type artist mitski
```
the result will look something like this:
```json
{
    "PageCount": 6,
    "Results": [
        {
            "Type": "b",
            "BandcampID": 2606977820,
            "SearchRank": 1,
            "ArtURL": "https://f4.bcbits.com/img/0046056430_23.jpg",
            "ItemURL": "https://mitski.bandcamp.com",
            "Heading": "Mitski",
            "Subheading": "New York, New York",
            "Detail": "genre: Alternative",
            "Tags": [
                "Alternative"
            ]
        },
        {
            "Type": "b",
            "BandcampID": 3346848374,
            "SearchRank": 2,
            "ArtURL": "https://f4.bcbits.com/img/0035375365_23.jpg",
            "ItemURL": "https://kinskiseattle.bandcamp.com",
            "Heading": "Kinski",
            "Subheading": "Seattle, Washington",
            "Detail": "genre: Alternative",
            "Tags": [
                "Alternative"
            ]
        },
        {
. . .
```
2. View the artist's page (the `ItemURL` string) using the `bandcandy band` command:
```bash
bandcandy band "https://mitski.bandcamp.com"
```
the result will likely look like this:
```json
{
    "title": "Mitski",
    "art_url": "https://f4.bcbits.com/img/0046056430_21.jpg",
    "location": "New York, New York",
    "band_links": [
        "http://mitski.com"
    ],
    "shows": null,
    "music": [
        {
            "art": "https://f4.bcbits.com/img/a0292266485_2.jpg",
            "title": "Puberty 2 (10th Anniversary Edition)",
            "url": "/album/puberty-2-10th-anniversary-edition"
        },
        {
            "art": "https://f4.bcbits.com/img/a2846043416_2.jpg",
            "title": "Nothing's About to Happen to Me",
            "url": "/album/nothings-about-to-happen-to-me"
        },
        {
            "art": "https://f4.bcbits.com/img/a2771200531_2.jpg",
            "title": "The Land Is Inhospitable and So Are We",
            "url": "/album/the-land-is-inhospitable-and-so-are-we"
        },
        {
            "art": "https://f4.bcbits.com/img/a3045628589_2.jpg",
            "title": "Laurel Hell",
            "url": "/album/laurel-hell"
        },
        {
. . .
```
3. View the page of a given album using the `bandcandy album` command:
```bash
bandcandy album "https://mitski.bandcamp.com/album/laurel-hell"
```
The result will look like this:
```json
{
    "title": "Laurel Hell",
    "band": "Mitski",
    "art_url": "https://f4.bcbits.com/img/a3045628589_10.jpg",
    "tracks": [
        {
            "title": "Valentine, Texas",
            "duration": 155016000000,
            "link": "https://t4.bcbits.com/stream/7d75d2e5626da1e57a9a27a243403746/mp3-128/1536122840?p=0\u0026ts=1798830749\u0026t=ae52581297fa5ed6b80f91e6a2e883c25b0536de\u0026token=1798830749_09f7956e8f37fd2d8a6ce615432d633b9d689a79",
            "album": "Laurel Hell",
            "band": "Mitski"
        },
        {
            "title": "Working for the Knife",
            "duration": 158618000000,
            "link": "https://t4.bcbits.com/stream/fcb6bcaa1ee6eb80c8506f14aa1e1a39/mp3-128/1999633421?p=0\u0026ts=1798830749\u0026t=a151cd1b55157cc647a5c8c7adafb4e1fb1f1a94\u0026token=1798830749_24917c00e1827654f2d9e1b58762f1ea07d61293",
            "album": "Laurel Hell",
            "band": "Mitski"
        },
        {
            "title": "Stay Soft",
            "duration": 196433000000,
            "link": "https://t4.bcbits.com/stream/47452fed24f155bf165fe66e2b8724e9/mp3-128/2685069620?p=0\u0026ts=1798830749\u0026t=77b8937eacab662a561243a504f3a460765aeca1\u0026token=1798830749_8ed6b2850df6a8971c7858b71555fc1ed69417ae",
            "album": "Laurel Hell",
            "band": "Mitski"
        },
. . .
```
4. Then play one of the tracks using the `link` value:
```bash
bandcandy player play "https://t4.bcbits.com/stream/. . ."
```

The `--tui` flag can be used to browse these pages with a TUI, instead of getting JSON output.
You can also use the [`bandcandy discover`](https://github.com/argotnaut/bandcandy/pull/8)
command to peruse the "discover" page instead
