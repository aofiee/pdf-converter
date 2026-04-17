package main

import (
	"crypto/rand"
	"flag"
	"fmt"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/gen2brain/go-fitz"
	"github.com/bmaupin/go-epub"
)

// Thai PUA to standard Unicode mapping
var thaiPUAMap = map[rune]string{
	'\uf701': "\u0e34", '\uf702': "\u0e35", '\uf703': "\u0e36",
	'\uf704': "\u0e37", '\uf705': "\u0e48", '\uf706': "\u0e49",
	'\uf707': "\u0e4a", '\uf708': "\u0e4b", '\uf709': "\u0e4c",
	'\uf70a': "\u0e48", '\uf70b': "\u0e49", '\uf70c': "\u0e4a",
	'\uf70d': "\u0e4b", '\uf70e': "\u0e4c", '\uf70f': "\u0e0d",
	'\uf710': "\u0e31", '\uf711': "", '\uf712': "\u0e47",
	'\uf713': "\u0e48", '\uf714': "\u0e49", '\uf715': "\u0e49",
	'\uf716': "\u0e4a", '\uf71b': "", '\uf71d': "\u0e2c",
}

var thaiConsonantPattern = regexp.MustCompile(`([ก-ฮ]) า`)
var chapterPattern = regexp.MustCompile(`(?m)^((?:บทที่|ตอนที่|ภาคที่|อารัมภบท)\s*(?:\d+)?(?:\s*[–\-])?.*)$`)

type Config struct {
	InputFile  string
	OutputFile string
	OutputType string // epub or azw3
}

type Chapter struct {
	Title string
	Body  string
}

func main() {
	config := parseFlags()

	if config.InputFile == "" {
		fmt.Println("Error: Input PDF file is required")
		flag.Usage()
		os.Exit(1)
	}

	if err := convertPDF(config); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\n✅ Successfully created: %s\n", config.OutputFile)
}

func parseFlags() Config {
	var config Config

	flag.StringVar(&config.InputFile, "input", "", "Input PDF file (required)")
	flag.StringVar(&config.InputFile, "i", "", "Input PDF file (shorthand)")
	flag.StringVar(&config.OutputFile, "output", "", "Output file (default: same name as PDF with new extension)")
	flag.StringVar(&config.OutputFile, "o", "", "Output file (shorthand)")
	flag.StringVar(&config.OutputType, "type", "epub", "Output type: epub or azw3 (default: epub)")
	flag.StringVar(&config.OutputType, "t", "epub", "Output type (shorthand)")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "PDF to EPUB/AZW3 Converter for Thai documents\n\n")
		fmt.Fprintf(os.Stderr, "Usage:\n")
		fmt.Fprintf(os.Stderr, "  %s -i <input.pdf> [-o <output>] [-t epub|azw3]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Examples:\n")
		fmt.Fprintf(os.Stderr, "  %s -i book.pdf\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -i book.pdf -o mybook.epub\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -i book.pdf -t azw3\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "\nFlags:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nNote:\n")
		fmt.Fprintf(os.Stderr, "  - For AZW3 output, Calibre must be installed (brew install calibre)\n")
		fmt.Fprintf(os.Stderr, "  - For scanned PDFs with OCR: python3 pdf2epub_ocr.py <file.pdf>\n")
		fmt.Fprintf(os.Stderr, "  - For DOCX output: python3 pdf2docx.py <file.pdf>\n")
	}

	flag.Parse()

	// Validate output type
	config.OutputType = strings.ToLower(config.OutputType)
	if config.OutputType != "epub" && config.OutputType != "azw3" {
		fmt.Printf("Invalid output type: %s (must be 'epub' or 'azw3')\n", config.OutputType)
		os.Exit(1)
	}

	// Generate output filename if not provided
	if config.OutputFile == "" {
		ext := filepath.Ext(config.InputFile)
		base := strings.TrimSuffix(config.InputFile, ext)
		config.OutputFile = base + "." + config.OutputType
	}

	return config
}

func convertPDF(config Config) error {
	fmt.Printf("Converting: %s\n", config.InputFile)
	fmt.Printf("Output: %s\n", config.OutputFile)
	fmt.Printf("Format: %s\n", strings.ToUpper(config.OutputType))

	// Extract text from PDF
	chapters, err := extractText(config)
	if err != nil {
		return fmt.Errorf("failed to extract text: %w", err)
	}

	// Extract cover image from first page
	coverPath, err := extractCover(config.InputFile)
	if err != nil {
		fmt.Printf("Warning: Could not extract cover: %v\n", err)
		coverPath = "" // Continue without cover
	}
	defer func() {
		if coverPath != "" {
			os.Remove(coverPath) // Clean up temp cover
		}
	}()

	// Create EPUB first
	epubPath := config.OutputFile
	if config.OutputType == "azw3" {
		// Create temporary EPUB file
		epubPath = strings.TrimSuffix(config.OutputFile, ".azw3") + "_temp.epub"
	}

	err = createEPUB(chapters, epubPath, coverPath, config)
	if err != nil {
		return err
	}

	// Convert to AZW3 if needed
	if config.OutputType == "azw3" {
		defer os.Remove(epubPath) // Clean up temp EPUB
		return convertEPUBtoAZW3(epubPath, config.OutputFile)
	}

	return nil
}

func extractText(config Config) ([]Chapter, error) {
	fmt.Println("\nExtracting text from PDF...")

	doc, err := fitz.New(config.InputFile)
	if err != nil {
		return nil, err
	}
	defer doc.Close()

	totalPages := doc.NumPage()
	fmt.Printf("Total pages: %d\n", totalPages)

	// Extract text from all pages
	var fullText strings.Builder

	for i := 0; i < totalPages; i++ {
		text, err := doc.Text(i)
		if err != nil {
			continue
		}

		if len(strings.TrimSpace(text)) > 0 {
			text = fixThaiText(text)
			fullText.WriteString(text)
			fullText.WriteString("\n")
		}

		if (i+1)%100 == 0 {
			fmt.Printf("  ...processed %d/%d pages\n", i+1, totalPages)
		}
	}

	fmt.Printf("Extracted text from %d pages.\n", totalPages)

	allText := fullText.String()
	if len(strings.TrimSpace(allText)) < 100 {
		return nil, fmt.Errorf("could not extract enough text from PDF\nPossibly a scanned PDF - use Python OCR script: python3 pdf2epub_ocr.py")
	}

	// Split into chapters
	chapters := splitChapters(allText)
	fmt.Printf("Total chapters: %d\n", len(chapters))

	return chapters, nil
}

func extractCover(pdfPath string) (string, error) {
	fmt.Println("Extracting cover from first page...")
	
	doc, err := fitz.New(pdfPath)
	if err != nil {
		return "", err
	}
	defer doc.Close()

	if doc.NumPage() == 0 {
		return "", fmt.Errorf("PDF has no pages")
	}

	// Get image of first page
	img, err := doc.Image(0)
	if err != nil {
		return "", err
	}

	// Save to temporary file
	tmpFile := filepath.Join(os.TempDir(), "cover_"+strings.ReplaceAll(filepath.Base(pdfPath), " ", "_")+".png")
	
	f, err := os.Create(tmpFile)
	if err != nil {
		return "", err
	}
	defer f.Close()

	// Encode as PNG
	err = png.Encode(f, img)
	if err != nil {
		os.Remove(tmpFile)
		return "", err
	}

	fmt.Printf("Cover extracted: %s\n", tmpFile)
	return tmpFile, nil
}

func formatThaiParagraphs(text string) []string {
	// Split text into lines
	lines := strings.Split(text, "\n")
	var paragraphs []string
	var currentPara strings.Builder

	for _, line := range lines {
		line = strings.TrimSpace(line)
		
		// Empty line = paragraph break
		if len(line) == 0 {
			if currentPara.Len() > 0 {
				paragraphs = append(paragraphs, currentPara.String())
				currentPara.Reset()
			}
			continue
		}

		// Check if line looks like a new paragraph
		// - Starts with common Thai paragraph indicators
		// - Is a short line (likely a heading or section break)
		isNewParagraph := false
		
		// Check for paragraph indicators
		if strings.HasPrefix(line, "บทที่") || 
		   strings.HasPrefix(line, "ตอนที่") ||
		   strings.HasPrefix(line, "ภาคที่") ||
		   strings.HasPrefix(line, "***") ||
		   strings.HasPrefix(line, "---") ||
		   strings.HasPrefix(line, "===") {
			isNewParagraph = true
		}
		
		// Check for very short lines (likely headers)
		if len(line) < 30 && currentPara.Len() > 100 {
			isNewParagraph = true
		}

		// Check if line ends with period or Thai sentence enders
		endsWithPeriod := strings.HasSuffix(line, ".") ||
			strings.HasSuffix(line, "。")

		if isNewParagraph && currentPara.Len() > 0 {
			paragraphs = append(paragraphs, currentPara.String())
			currentPara.Reset()
		}

		// Add line to current paragraph
		if currentPara.Len() > 0 {
			// Check if we need space between lines
			// Thai text doesn't need spaces
			lastStr := currentPara.String()
			if len(lastStr) > 0 {
				lastChar := []rune(lastStr)[len([]rune(lastStr))-1]
				firstChar := []rune(line)[0]
				
				// Thai characters range: 0x0E00-0x0E7F
				isThai := (lastChar >= 0x0E00 && lastChar <= 0x0E7F) || 
				          (firstChar >= 0x0E00 && firstChar <= 0x0E7F)
				
				if isThai {
					// No space needed for Thai text
					currentPara.WriteString(line)
				} else {
					currentPara.WriteString(" " + line)
				}
			} else {
				currentPara.WriteString(line)
			}
		} else {
			currentPara.WriteString(line)
		}

		// If line ends with sentence ender and is long enough, might be paragraph end
		if endsWithPeriod && currentPara.Len() > 200 {
			paragraphs = append(paragraphs, currentPara.String())
			currentPara.Reset()
		}
	}

	// Add remaining text
	if currentPara.Len() > 0 {
		paragraphs = append(paragraphs, currentPara.String())
	}

	return paragraphs
}

func fixThaiText(text string) string {
	// Replace PUA characters
	var result strings.Builder
	for _, r := range text {
		if replacement, ok := thaiPUAMap[r]; ok {
			result.WriteString(replacement)
		} else {
			result.WriteRune(r)
		}
	}

	text = result.String()

	// Normalize nikhahit + sara aa → sara am: ํา → ำ
	text = strings.ReplaceAll(text, "\u0e4d\u0e32", "\u0e33")

	// Fix broken ำ: consonant + space + า → consonant + ำ
	text = thaiConsonantPattern.ReplaceAllString(text, "$1ำ")

	return text
}

func splitChapters(text string) []Chapter {
	// Use pre-compiled pattern
	matches := chapterPattern.FindAllStringIndex(text, -1)
	matchTexts := chapterPattern.FindAllString(text, -1)

	var chapters []Chapter

	// Add intro if exists
	if len(matches) > 0 && matches[0][0] > 100 {
		intro := strings.TrimSpace(text[:matches[0][0]])
		if len(intro) > 0 {
			chapters = append(chapters, Chapter{
				Title: "บทนำ",
				Body:  intro,
			})
		}
	}

	// Add chapters
	for i, match := range matches {
		title := matchTexts[i]
		start := match[1]
		end := len(text)
		if i+1 < len(matches) {
			end = matches[i+1][0]
		}

		body := strings.TrimSpace(text[start:end])
		chapters = append(chapters, Chapter{
			Title: strings.TrimSpace(title),
			Body:  body,
		})
	}

	// If no chapters found, create single chapter
	if len(chapters) == 0 {
		chapters = append(chapters, Chapter{
			Title: "เนื้อหาทั้งหมด",
			Body:  text,
		})
	}

	return chapters
}

func createEPUB(chapters []Chapter, outputPath string, coverPath string, config Config) error {
	fmt.Println("\nCreating EPUB...")

	bookName := strings.TrimSuffix(filepath.Base(config.InputFile), filepath.Ext(config.InputFile))

	e := epub.NewEpub(bookName)
	
	// Set metadata for better preview and compatibility
	e.SetLang("th")
	e.SetTitle(bookName)
	e.SetAuthor("Unknown")
	e.SetDescription("Converted from PDF to EPUB with Thai language support")
	
	// Set identifier (required for EPUB validation)
	e.SetIdentifier(fmt.Sprintf("urn:uuid:%s", generateUUID()))

	// Add cover image if available
	if coverPath != "" {
		coverImgPath, err := e.AddImage(coverPath, "")
		if err != nil {
			fmt.Printf("Warning: Could not add cover to EPUB: %v\n", err)
		} else {
			e.SetCover(coverImgPath, "")
			fmt.Println("Cover added to EPUB")
		}
	}

	// Add CSS
	css := `
body {
    font-family: serif;
    line-height: 1.8;
    text-align: justify;
    margin: 1em;
}
h1 {
    text-align: center;
    font-size: 1.4em;
    margin: 1.5em 0 1em 0;
    line-height: 1.4;
}
p {
    text-indent: 2em;
    margin: 0.4em 0;
}
`
	cssPath, _ := e.AddCSS(css, "")

	// Add chapters
	for i, chapter := range chapters {
		var content strings.Builder

		// Add title
		content.WriteString(fmt.Sprintf("<h1>%s</h1>\n", escapeHTML(chapter.Title)))

		// Add paragraphs - merge continuous lines
		paragraphs := formatThaiParagraphs(chapter.Body)
		for _, para := range paragraphs {
			if len(para) > 0 {
				content.WriteString(fmt.Sprintf("<p>%s</p>\n", escapeHTML(para)))
			}
		}

		_, err := e.AddSection(content.String(), chapter.Title, "", cssPath)
		if err != nil {
			return err
		}

		if (i+1)%50 == 0 {
			fmt.Printf("  ...built %d/%d chapters\n", i+1, len(chapters))
		}
	}

	fmt.Printf("\nWriting EPUB to %s...\n", outputPath)
	return e.Write(outputPath)
}

func generateUUID() string {
	// Generate a simple UUID v4
	b := make([]byte, 16)
	rand.Read(b)
	return fmt.Sprintf("%x-%x-%x-%x-%x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func convertEPUBtoAZW3(epubPath, azw3Path string) error {
	fmt.Printf("\nConverting EPUB to AZW3...\n")
	
	// Check if ebook-convert is available
	cmd := exec.Command("ebook-convert", "--version")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("Calibre not found. Please install: brew install calibre")
	}

	// Convert EPUB to AZW3
	cmd = exec.Command("ebook-convert", epubPath, azw3Path, "--enable-heuristics")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("conversion failed: %w\nOutput: %s", err, string(output))
	}

	fmt.Printf("Successfully converted to AZW3\n")
	return nil
}

func escapeHTML(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	return s
}
