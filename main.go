package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"log"
	"os"
	"path/filepath"
	"strings"

	_ "image/gif"
	_ "image/jpeg"
	"image/png"

	"golang.org/x/image/draw"
)

// We get the user input with this function
func getUserInput(prompt string, r *bufio.Reader) (string, error) {

	// print the prompt
	fmt.Print(prompt)

	// read the string from user until a new line \n
	text, err := r.ReadString('\n')
	if err != nil {
		return "", err
	}

	// trim the whitespace from the input
	return strings.TrimSpace(text), nil

}

const webmanifestFileName = "site.webmanifest"

/** Favicon ico image generation - what we are generating
// The favicon file itself in 16x16 ico, 16x16 png, 32x32 png
// Favicons for diferent mobile versions Apple touch icon 180x180, android-chrome-192x192, android-chrome-512x512
// site.webmanifest file
**/

type FaviconSpec struct {
	Width    int
	Height   int
	Filename string
	Format   string // png, ico etc
}

// WebManifest struct is the structure of the webmanifest file to be created
type WebManifest struct {
	Name            string         `json:"name,omitempty"`
	ShortName       string         `json:"short_name,omitempty"`
	Icons           []ManifestIcon `json:"icons,omitempty"`
	ThemeColor      string         `json:"theme_color,omitempty"`
	BackgroundColor string         `json:"background_color,omitempty"`
	Display         string         `json:"display,omitempty"`
}

type ManifestIcon struct {
	Src   string `json:"src,omitempty"`
	Sizes string `json:"sizes,omitempty"`
	Type  string `json:"type,omitempty"`
}

// Method to write into the webmanifest file
func (m *WebManifest) Add(name, shName string) WebManifest {

	manifest := WebManifest{
		Name:      name,
		ShortName: shName,
		Icons: []ManifestIcon{
			{Src: "android-chrome-192x192.png", Sizes: "192x192", Type: "image/png"},
			{Src: "android-chrome-512x512.png", Sizes: "512x512", Type: "image/png"},
		},
		ThemeColor:      "#6B0F1A",
		BackgroundColor: "#FAF9F6",
		Display:         "standalone",
	}

	return manifest

}

var webmanifestFile = WebManifest{}

var faviconSpecs = []FaviconSpec{
	{16, 16, "favicon.ico", "ico"},
	{16, 16, "favicon-16x16.png", "png"},
	{32, 32, "favicon-32x32.png", "png"},
	{180, 180, "apple-touch-icon-180x180.png", "png"},
	{192, 192, "android-chrome-192x192.png", "png"},
	{512, 512, "android-chrome-512x512.png", "png"},
}

// function to resize images
func resizeImage(src image.Image, weight, height int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, weight, height))

	// we have to use CatmullRom to make the edges sharper for icons and logos
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)

	return dst
}

// generateFavicons function takes an image and generates the different favicon with their sizes to the output drectory
func generateFavicons(src image.Image, projectName, ProjectShName string) error {

	folderName := projectName + "-Favicon"

	if err := os.MkdirAll(folderName, 0755); err != nil {
		return fmt.Errorf("create output dir: %w", err)
	}

	// Right here, we create our site.webmanifest file
	webmanifestFile = webmanifestFile.Add(projectName, ProjectShName)
	data, err := json.Marshal(webmanifestFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Json: %s", err)
		os.Exit(2)
	}

	// Add file to the created directory
	newPath := filepath.Join(folderName, webmanifestFileName)
	if err := os.WriteFile(newPath, data, 0644); err != nil {
		return fmt.Errorf("write manifest: %w", err)
	}

	for _, spec := range faviconSpecs {
		resized := resizeImage(src, spec.Width, spec.Height)

		outPath := filepath.Join(folderName, spec.Filename)

		outFile, err := os.Create(outPath)
		if err != nil {
			return fmt.Errorf("create %s: %w", spec.Filename, err)
		}

		switch spec.Format {
		case "png":
			if err := png.Encode(outFile, resized); err != nil {
				outFile.Close()
				return fmt.Errorf("encode png %s: %w", spec.Filename, err)
			}

		case "ico":
			// Go's standard library does not include an ICO encoder;
			// so we embed PNG data in an ICO container.
			if err := png.Encode(outFile, resized); err != nil {
				outFile.Close()
				return fmt.Errorf("encode png %s: %w", spec.Filename, err)
			}
		default:
			outFile.Close()
			return fmt.Errorf("unsupported output format %q", spec.Format)
		}

		if err := outFile.Close(); err != nil {
			return fmt.Errorf("close %s: %w", spec.Filename, err)
		}
	}

	return nil
}

func setupUsage() {
	flag.Usage = func() {
		out := flag.CommandLine.Output()
		fmt.Fprintln(out, "CLIMATE - Developer CLI for local web build assets")
		fmt.Fprintln(out)
		fmt.Fprintln(out, "Usage:")
		fmt.Fprintln(out, "  climate [flags]")
		fmt.Fprintln(out)
		fmt.Fprintln(out, "Flags:")
		flag.PrintDefaults()
		fmt.Fprintln(out)
		fmt.Fprintln(out, "Examples:")
		fmt.Fprintln(out, "  climate -favicon")
		fmt.Fprintln(out, "  climate -h")
	}
}

func main() {

	// imagePath variable holds the flag string
	favicon := flag.Bool("favicon", false, "Generate favicons of different sizes for you website with a site.webmanifest file")
	setupUsage()
	flag.Parse()

	switch {
	// This block *favicon holds all codes to create our favicons
	case *favicon:
		reader := bufio.NewReader(os.Stdin)
		input, err := getUserInput("Enter path Directory to image file: ", reader)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Input: %v", err)
			os.Exit(1)
		}

		// we verify the user input
		if input == "" {
			fmt.Fprintln(os.Stderr, "Error: A path to an image is required (eg: path/to/image.jpg)")
			flag.Usage()
			os.Exit(1)
		}

		// stripping "" if found
		cleanInput := stripInput(input)

		// ext slice holds the valid image file extensions. ".bmp", ".webp" formats will be added in a later time
		ext := []string{".jpg", ".jpeg", ".png", ".gif"}

		lowerPath := strings.ToLower(filepath.Ext(cleanInput))

		// instantiante isValidExt to chceck if it's true
		isValidExt := false

		for _, value := range ext {
			if lowerPath == value {
				isValidExt = true
				break
			}
		}

		if !isValidExt {
			fmt.Fprintf(os.Stderr, "The file extension %s is not valid. Please provide a valid image file with one of the following extensions: %v\n", lowerPath, ext)
			os.Exit(1)
		}

		// we need to decode the image file with os package
		file, err := os.Open(cleanInput)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error opening file: %v\n", err)
			os.Exit(1)
		}
		defer file.Close()

		m, _, err := image.Decode(file)
		if err != nil {
			log.Fatal(err)
		}

		reader = bufio.NewReader(os.Stdin)
		inputName, err := getUserInput("Enter project name: ", reader)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error with input %v: ", err)
			os.Exit(1)
		}

		reader = bufio.NewReader(os.Stdin)
		inputShName, err := getUserInput("Enter short name: ", reader)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error with input %v: ", err)
			os.Exit(1)
		}

		if err := generateFavicons(m, inputName, inputShName); err != nil {
			log.Fatal(err)
		}

	default:
		fmt.Fprintln(os.Stdout, "No flag selected - use -h / --help to see list of available flags")
		flag.Usage()
		os.Exit(0)

	}

}

// stripInput srips any leading spaces, and characters
func stripInput(s string) string {
	s = strings.Trim(strings.TrimSpace(s), "\"'")
	return s

}

