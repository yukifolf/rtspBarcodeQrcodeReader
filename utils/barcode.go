package utils

import (
	"fmt"
	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/oned"
	"github.com/makiuchi-d/gozxing/qrcode"
	"image"
	"image/color"
	"log"
	"strings"
	"time"

	"gocv.io/x/gocv"
)

// BarcodeReader handles RTSP stream reading and QR/Barcode detection
type BarcodeReader struct {
	StreamURL string
	Logger    *log.Logger
}

// StartScanning connects to the RTSP stream and scans for QR/Barcodes using gozxing
func (b *BarcodeReader) StartScanningWithTimeout(callback func(string), stopChan <-chan bool) error {
	b.Logger.Printf("Connecting to RTSP stream: %s", b.StreamURL)
	webcam, err := gocv.OpenVideoCapture(b.StreamURL)
	if err != nil {
		return fmt.Errorf("error opening RTSP stream: %w", err)
	}
	defer webcam.Close()

	img := gocv.NewMat()
	defer img.Close()

	b.Logger.Println("Starting barcode/qrcode scanning (with timeout)...")
	frameCount := 0

	for {
		select {
		case <-stopChan:
			b.Logger.Println("Stopping scanning due to timeout.")
			return nil
		default:
			if ok := webcam.Read(&img); !ok || img.Empty() {
				b.Logger.Println("Error reading from stream or empty frame.")
				time.Sleep(100 * time.Millisecond)
				continue
			}

			frameCount++
			if frameCount%3 != 0 {
				continue
			}

			grayImg, err := gocvToGrayImage(&img)
			if err != nil {
				b.Logger.Printf("Error converting frame to image: %v", err)
				continue
			}

			// Prepare image for decoding
			source := gozxing.NewLuminanceSourceFromImage(grayImg)

			binarizer := gozxing.NewHybridBinarizer(source)

			bitmap, err := gozxing.NewBinaryBitmap(binarizer)
			if err != nil {
				b.Logger.Printf("Error creating binary bitmap: %v", err)
				continue
			}

			// Decode QR Code
			qrReader := qrcode.NewQRCodeReader()
			result, err := qrReader.Decode(bitmap, nil)
			if err == nil && result != nil {
				b.Logger.Printf("QR Code detected: %s", result.GetText())
				callback(strings.TrimSpace(result.GetText()))
				continue
			}

			// Try various barcodes
			readers := []gozxing.Reader{
				oned.NewCode128Reader(),
				oned.NewEAN13Reader(),
				oned.NewEAN8Reader(),
				oned.NewUPCAReader(),
				oned.NewUPCEReader(),
			}

			for _, reader := range readers {
				result, err = reader.Decode(bitmap, nil)
				if err == nil && result != nil {
					b.Logger.Printf("Barcode detected: %s", result.GetText())
					callback(strings.TrimSpace(result.GetText()))
					break
				}
			}
		}
	}
}

func gocvToGrayImage(mat *gocv.Mat) (*image.Gray, error) {
	if mat.Empty() {
		return nil, fmt.Errorf("empty image")
	}

	// Ensure it's grayscale
	gray := gocv.NewMat()
	defer gray.Close()

	if mat.Channels() > 1 {
		gocv.CvtColor(*mat, &gray, gocv.ColorBGRToGray)
	} else {
		gray = *mat
	}

	img := image.NewGray(image.Rect(0, 0, gray.Cols(), gray.Rows()))
	for y := 0; y < gray.Rows(); y++ {
		for x := 0; x < gray.Cols(); x++ {
			pixel := gray.GetUCharAt(y, x)
			img.SetGray(x, y, color.Gray{Y: pixel})
		}
	}

	return img, nil
}

// NewBarcodeReader creates a new BarcodeReader instance
func NewBarcodeReader(streamURL string, logger *log.Logger) *BarcodeReader {
	return &BarcodeReader{
		StreamURL: streamURL,
		Logger:    logger,
	}
}
