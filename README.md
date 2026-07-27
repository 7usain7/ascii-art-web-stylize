# ASCII Art Web Stylize

## Description
A web application that converts text to ASCII art using different banners (standard, shadow, thinkertoy), with more decoration for better look.

## Authors
Hussain (7usain7)

## Usage
1. Clone the repository
2. Run the server: `go run main.go`
3. Open your browser and navigate to `http://localhost:8080`

## Implementation Details
The application consists of:
- A Go HTTP server that handles requests
- HTML templates for the user interface
- ASCII art generation logic that takes text as an input and converts it to the art

The algorithm works by:
1. Reading the selected banner file (standard, shadow, or thinkertoy)
2. Processing each character in the input text
3. Building the ASCII art line by line
4. Formatting the output with proper line breaks

## Features
- Three different ASCII art styles
- Web interface with form input
- Error handling for invalid input

## License

This project is proprietary. The code is publicly visible for portfolio and viewing purposes only. No unauthorized copying, modification, or distribution is permitted. See [LICENSE](LICENSE) for details.
