# CLI MATE

CLIMATE is a command-line tool for developers to get things done right there in the terminal. <br>
Generate <i> Favicons,</i> <i> SEO meat tages,</i> <i> OpenGraph tags,</i> <i> Image background remver, etc</i> 

## Motivation
I wanted a way to do most of my web development task offline, without searching google for tools and having to subscribe or <i>watch</i> an <i>ad</i> in order to access sch features.<br>
CLIMATE makes it easy to;<br>
<li><b>Generate Favicons</b> of different sizes with a webmainfest</li>
<li>Image/file size compression</li>
<li>Image backgrond remover etc</li>
<li>Generate SEO Meta tags, OpenGraph tags</li>
<li>robots.txt & sitemap file</li>

* Please note: all features haven't been added yet. As time goes on i'll keep updating this repo with more new exciting features

## 🚀 Quickstart
### 1. Install `climate`
Make sure Go is installed and your Go  binary directory (`$(go env GOPATH)/bin`) is in your `PATH`
RUN
```bash
go install github.com/emmaopara/climate@latest
```
### 2. Navigate to the folder where you want your generated files and run:

```bash
climate -favicon
```
If there any prompts, follow the prompt and your generated folder/files will be saved in the working directory

### 3. View Available Flags
```bash
climate -h
```

* **Current Working Directory (CWD):** The active folder in a user's shell when a command runs; relative paths resolve from here unless explicitly anchored elsewhere.
* **`GOPATH/bin` & `PATH`:** Where `go install` places compiled binaries (`go env GOPATH`), which must be listed in `PATH` so the OS finds `climate` globally.

## Usage

Available Flags
* **`-favicon`** - Generate favicons of different sizes (192x192, 512x512, 180x180, 16x16, 32x32) with an ICO favicon and a webmanifest file
* **`-h`**       - See the list of available flags

### Example

1. Generate favicon

```bash
climate -favicon
```
2. Enter directory to the image you wish to use. You can easily copy this by right click and copy path.<br>

e.g path/to/image.jpg

3. Enter Project name -  basically your website name
e.g schoolPortal

4. Enter short name for your project -  This is used to create the webmanifest file
e.g schP

## 🤝 Contribution

### Clone the repo

```bash
git clone https://github.com/emmaopara/climate@latest
cd climate
```

### Run the project

```bash
go run ./cmd/main.go `<flag>`
```

### Submit a pull request

If you wish to add a feature, go ahead to fork the repository and open a pull request

