# Description:
The project hosts a Go-based web server that transforms user-inputted text into ASCII art. The users interact via a simple web interface, where they can enter a short text message and select their preferred banner style, choosing from Standard, Shadow, or Thinkertoy fonts. The server processes the request and displays the resulting formatted ASCII art in the /ascii-art result page.

# Authors:
- Ahmed AlMerbati
- Jaber Bader

# Usage: How to run?
1. Run the command "go run ." or "go run main.go" in the terminal to start the server (make sure you are in the right directory, which is /ascii-art-web).
2. Open your local browser on http://localhost:8080 after running the command.
3. Select the font type you want from the three options: standard, thinkertoy or shadow.
4. Type any text into the textarea field (Keep in mind there is a limit of 100 characters).
5. Press the "Submit" button to generate your ASCII art.
6. Optional: If you want to save your art to a txt file, click on the "Save" button.
7. Optional: If you want to generate more art, click on the "Generate Art" button and repeat steps 3-5.

# Implementation details: Algorithm
Front-end:
The input form on the root path collects user input and sends it via POST to the /ascii-art endpoint. The resulting page allows the user to download the generated art via another POST to /save.

Back-end:
The Go server handles requests, validating input requests and processes the ASCII art. The code deals with different errors - ranging from user misinputs, incorrect text format (not within ASCII range), too small/large an input. 
