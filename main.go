package main

import (
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func main() {
	if len(os.Args) != 3 {
		log.Fatalf("Usage: %s input_dir output_dir", os.Args[0])
	}

	inputDir := os.Args[1]
	outputDir := os.Args[2]

	if err := os.MkdirAll(filepath.Join(outputDir, "image"), 0755); err != nil {
		log.Fatalf("Failed to create output directory: %v", err)
	}

	entries, err := os.ReadDir(inputDir)
	if err != nil {
		log.Fatalf("Failed to read input directory: %v", err)
	}

	for _, entry := range entries {
		inputPath := filepath.Join(inputDir, entry.Name())
		outputPath := filepath.Join(outputDir, entry.Name())

		switch strings.ToLower(filepath.Ext(entry.Name())) {
		case ".md":
			processMarkdownFile(inputPath, outputPath)
		case ".jpg", ".jpeg", ".png", ".gif":
			imageOutputPath := filepath.Join(outputDir, "image", entry.Name())
			compressImageFile(inputPath, imageOutputPath)
		default:
			if !entry.IsDir() {
				copyFile(inputPath, outputPath)
			}
		}
	}

	fmt.Println("Done.")
}

func processMarkdownFile(src, dst string) {
	content, err := os.ReadFile(src)
	if err != nil {
		log.Printf("Failed to read markdown file %s: %v", src, err)
		return
	}

	re := regexp.MustCompile(`\[\[(.*?)\]\]`)
	newContent := re.ReplaceAllStringFunc(string(content), func(link string) string {
		pageName := strings.Trim(link, "[]")
		ext := strings.ToLower(filepath.Ext(pageName))
		if ext == ".jpg" || ext == ".jpeg" || ext == ".png" || ext == ".gif" {
			return fmt.Sprintf("![](/image/%s)", pageName)
		} else if ext == ".md" {
			return fmt.Sprintf("[](.%s)", pageName)
		} else {
			return fmt.Sprintf("[](.%s.md)", pageName)
		}
	})

	if err := os.WriteFile(dst, []byte(newContent), 0644); err != nil {
		log.Printf("Failed to write markdown file %s: %v", dst, err)
	} else {
		log.Printf("Processed markdown: %s", dst)
	}
}

func compressImageFile(src, dst string) {
	file, err := os.Open(src)
	if err != nil {
		log.Printf("Failed to open image file %s: %v", src, err)
		return
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		log.Printf("Failed to decode image file %s: %v", src, err)
		copyFile(src, dst) // If decoding fails, just copy the original
		return
	}

	out, err := os.Create(dst)
	if err != nil {
		log.Printf("Failed to create image file %s: %v", dst, err)
		return
	}
	defer out.Close()

	opts := &jpeg.Options{Quality: 75}
	if err := jpeg.Encode(out, img, opts); err != nil {
		log.Printf("Failed to encode image file %s: %v", dst, err)
	} else {
		log.Printf("Compressed image: %s", dst)
	}
}

func copyFile(src, dst string) {
	sourceFile, err := os.Open(src)
	if err != nil {
		log.Printf("Failed to open source file %s: %v", src, err)
		return
	}
	defer sourceFile.Close()

	destinationFile, err := os.Create(dst)
	if err != nil {
		log.Printf("Failed to create destination file %s: %v", dst, err)
		return
	}
	defer destinationFile.Close()

	_, err = io.Copy(destinationFile, sourceFile)
	if err != nil {
		log.Printf("Failed to copy file from %s to %s: %v", src, dst, err)
	} else {
		log.Printf("Copied file: %s", dst)
	}
}
