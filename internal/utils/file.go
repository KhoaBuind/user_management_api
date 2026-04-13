package utils

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

var allowExt = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
}

var allowMineType = map[string]bool{
	"image/jpeg": true,
	"image/jpg":  true,
	"image/png":  true,
}

const MaxSize = 5 << 20

func ValidateAndSaveFile(fileHeader *multipart.FileHeader, uploadDir string) (string, error) {
	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	if !allowExt[ext] {
		return fileHeader.Filename, errors.New("file extension not allowed")
	}
	if fileHeader.Size > MaxSize {
		return fileHeader.Filename, errors.New("file too large")
	}
	file, err := fileHeader.Open()
	if err != nil {
		return fileHeader.Filename, errors.New("Can not open file")
	}
	defer file.Close()

	buffer := make([]byte, 512)
	_, err = file.Read(buffer)
	if err != nil {
		return fileHeader.Filename, errors.New("can not read file")
	}

	mimeType := http.DetectContentType(buffer)
	if !allowMineType[mimeType] {
		return fileHeader.Filename, errors.New("file type not allowed")
	}

	//Change file Name
	originalFilename := fileHeader.Filename
	newFileName := getAvailableFileName(uploadDir, originalFilename)

	if err = os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		return "", errors.New("can not create upload dir")
	}

	savePath := filepath.Join(uploadDir, newFileName)
	if err = saveFile(fileHeader, savePath); err != nil {
		return "", err
	}

	return newFileName, nil
}

func getAvailableFileName(dir, fileName string) string {
	ext := filepath.Ext(fileName)
	name := strings.TrimSuffix(fileName, ext)

	newName := fileName
	counter := 1

	for {
		if _, err := os.Stat(filepath.Join(dir, newName)); os.IsNotExist(err) {
			break
		}
		newName = fmt.Sprintf("%s_%d%s", name, counter, ext)
		counter++
	}
	return newName
}

func saveFile(fileHeader *multipart.FileHeader, dst string) error {
	src, err := fileHeader.Open()
	if err != nil {
		return err
	}
	defer src.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, src)

	return err
}
