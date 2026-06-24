package main

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/color/palette"
	"image/draw"
	"image/gif"
	"image/png"
	"os"
	"path/filepath"
	"stereogram"
	"strings"

	"github.com/spf13/cobra"
)

var colorData string
var depthData string
var outputPath string
var hintDx int
var hintDy int
var hintDt int
var hintDr int
var pixelShift int
var invertDepth bool
var fixNoise bool
var frameDelay int
var genCmd = &cobra.Command{
	Use:   "gen",
	Short: "Create a new autostereogram",
	Long:  "Create a new autostereogram, using the provided flags to either load or generate the color and depth maps. Output dimensions will be inferred from the input where possible, but when not possible you may have to specify x, y, r, and t to help the command with the output dimensions.",
	Args:  cobra.ExactArgs(0),
	Run: func(cmd *cobra.Command, args []string) {
		err := newCmdRun()
		if err != nil {
			fmt.Println("Error:", err.Error())
			os.Exit(1)
		}
	},
}

func init() {
	genCmd.Flags().StringVarP(&colorData, "color-source", "c", ":noise-grey", "The color data to use for the image, can be either a path or one of :noise-grey, :noise-rgb, :noise-bw")
	genCmd.Flags().StringVarP(&depthData, "depth-source", "d", ":circle", "The depth data to use for the image, can be either a path or one of :circle, :square")
	genCmd.Flags().StringVarP(&outputPath, "output-path", "o", "./stereogram.png", "The output path of the generated stereogram, can be a .png or .gif (png must have only one-frame inputs)")
	genCmd.Flags().IntVarP(&hintDx, "hint-width", "x", 0, "Hint for the x dimension of the output, do not need to specify if it can be inferred")
	genCmd.Flags().IntVarP(&hintDy, "hint-height", "y", 0, "Hint for the y dimension of the output, do not need to specify if it can be inferred")
	genCmd.Flags().IntVarP(&hintDt, "hint-frames", "f", 0, "Hint for the t dimension of the output, do not need to specify if it can be inferred")
	genCmd.Flags().IntVarP(&hintDr, "hint-repeat-width", "r", 0, "Hint for the repeat dimension of the output, do not need to specify if it can be inferred")
	genCmd.Flags().IntVarP(&pixelShift, "pixel-shift", "p", 8, "How far at maximum can a pixel be moved")
	genCmd.Flags().BoolVarP(&invertDepth, "invert-depth", "i", false, "Should the depth map be inverted")
	genCmd.Flags().BoolVarP(&fixNoise, "fix-noise", "n", false, "Should the generated noise stay consistent even over multiple frames")
	genCmd.Flags().IntVarP(&frameDelay, "frame-time", "t", 15, "If rendering more than one frame, how long should one frame take")
	rootCmd.AddCommand(genCmd)
}

func newCmdRun() error {
	constraints := stereogram.DimensionsConstraints{}
	setDefaultValues(&constraints)
	err := setDepthValues(&constraints)
	if err != nil {
		return errors.Join(errors.New("failed to read depth dimensions"), err)
	}
	err = setColorValues(&constraints)
	if err != nil {
		return errors.Join(errors.New("failed to read color dimensions"), err)
	}
	instructions, err := stereogram.SolveDimensions(constraints)
	if err != nil {
		return errors.Join(errors.New("failed to compute output dimensions"), err)
	}
	colorMap, err := loadColor(instructions)
	if err != nil {
		return errors.Join(errors.New("failed to create color map"), err)
	}
	depthMap, err := loadDepth(instructions)
	if err != nil {
		return errors.Join(errors.New("failed to create depth map"), err)
	}
	result, err := stereogram.Generate(colorMap, depthMap, instructions.ResultingDimensions, float64(pixelShift))
	if err != nil {
		return errors.Join(errors.New("failed to generate result"), err)
	}
	err = saveResult(result)
	if err != nil {
		return errors.Join(errors.New("failed to save result"), err)
	}
	fmt.Printf("Saved result to %s, with dimensions %v\n", outputPath, instructions.ResultingDimensions)
	return nil
}

func setDefaultValues(constraints *stereogram.DimensionsConstraints) {
	constraints.ColorFrames = hintDt
	constraints.ColorHeight = hintDy
	constraints.ColorWidth = hintDr
	constraints.DepthFrames = hintDt
	constraints.DepthHeight = hintDy
	constraints.DepthWidth = hintDx
}

func setDepthValues(constraints *stereogram.DimensionsConstraints) error {
	if strings.HasPrefix(depthData, ":") {
		return nil
	}
	imgs, err := loadImages(depthData)
	if err != nil {
		return err
	}
	constraints.DepthWidth = imgs[0].Bounds().Dx()
	constraints.DepthHeight = imgs[0].Bounds().Dy()
	constraints.DepthFrames = len(imgs)
	return nil
}

func setColorValues(constraints *stereogram.DimensionsConstraints) error {
	if strings.HasPrefix(colorData, ":") {
		return nil
	}
	imgs, err := loadImages(colorData)
	if err != nil {
		return err
	}
	constraints.ColorWidth = imgs[0].Bounds().Dx()
	constraints.ColorHeight = imgs[0].Bounds().Dy()
	constraints.ColorFrames = len(imgs)
	return nil
}

func loadColor(instructions stereogram.TilingInstructions) (stereogram.Source[color.Color], error) {
	var src stereogram.Source[color.Color]
	var err error
	if strings.HasPrefix(colorData, ":") {
		switch colorData {
		case ":noise-rgb":
			src, err = stereogram.NewRandomPixelsSource(instructions.ResultingDimensions.Period, instructions.ResultingDimensions.Height, instructions.ResultingDimensions.Frames, stereogram.FillFullColor, !fixNoise)
		case ":noise-grey", ":noise-gray":
			src, err = stereogram.NewRandomPixelsSource(instructions.ResultingDimensions.Period, instructions.ResultingDimensions.Height, instructions.ResultingDimensions.Frames, stereogram.FillGreyscale, !fixNoise)
		case ":noise-bw":
			src, err = stereogram.NewRandomPixelsSource(instructions.ResultingDimensions.Period, instructions.ResultingDimensions.Height, instructions.ResultingDimensions.Frames, stereogram.FillBlandAndWhite, !fixNoise)
		default:
			err = fmt.Errorf("unrecognised type of generated color map: %v", colorData)
		}
		if err != nil {
			return nil, err
		}
	} else {
		imgs, err := loadImages(colorData)
		if err != nil {
			return nil, err
		}
		src, err = stereogram.NewImagesSource(imgs...)
		if err != nil {
			return nil, err
		}
	}
	src, err = stereogram.Tile(src, 1, instructions.ColorVerticalTiling, instructions.ColorFrameTiling)
	if err != nil {
		return nil, err
	}
	return src, nil
}

func loadDepth(instructions stereogram.TilingInstructions) (stereogram.Source[float64], error) {
	var src stereogram.Source[float64]
	var err error
	if strings.HasPrefix(depthData, ":") {
		switch depthData {
		case ":circle":
			src = stereogram.NewCircleSource(instructions.ResultingDimensions.Width, instructions.ResultingDimensions.Height, instructions.ResultingDimensions.Frames)
		default:
			err = fmt.Errorf("unrecognised type of generated depth map: %v", depthData)
		}
		if err != nil {
			return nil, err
		}
	} else {
		imgs, err := loadImages(depthData)
		if err != nil {
			return nil, err
		}
		srcColor, err := stereogram.NewImagesSource(imgs...)
		if err != nil {
			return nil, err
		}
		src, err = stereogram.GreyVal(srcColor)
		if err != nil {
			return nil, err
		}
	}
	src, err = stereogram.Tile(src, 1, 1, instructions.DepthFrameTiling)
	if err != nil {
		return nil, err
	}
	if invertDepth {
		src = stereogram.Invert(src)
	}
	return src, nil
}

func saveResult(frames []image.Image) error {
	switch filepath.Ext(outputPath) {
	case ".png":
		if len(frames) != 1 {
			return fmt.Errorf("can only save single frame sterograms to .png but there were %d frames", frames)
		}
		return savePNG(frames[0])
	case ".gif":
		return saveGIF(frames, frameDelay)
	default:
		return fmt.Errorf("unrecognised output file type %s", filepath.Ext(outputPath))
	}
}

func savePNG(frame image.Image) error {
	f, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer f.Close()
	err = png.Encode(f, frame)
	if err != nil {
		return err
	}
	return nil
}

func saveGIF(frames []image.Image, delay int) error {
	g := &gif.GIF{}
	for _, img := range frames {
		bounds := img.Bounds()
		paletted := image.NewPaletted(bounds, palette.Plan9)
		draw.FloydSteinberg.Draw(paletted, bounds, img, image.Point{})
		g.Image = append(g.Image, paletted)
		g.Delay = append(g.Delay, delay)
	}
	f, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer f.Close()
	return gif.EncodeAll(f, g)
}

func loadImages(filename string) ([]image.Image, error) {
	switch filepath.Ext(filename) {
	case ".png":
		return loadFlatImage(filename)
	case ".gif":
		return loadGIF(filename)
	default:
		return nil, fmt.Errorf("unrecognised input file type %s", filepath.Ext(filename))
	}
}

func loadFlatImage(filename string) ([]image.Image, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}

	return []image.Image{img}, nil
}

func loadGIF(filename string) ([]image.Image, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	g, err := gif.DecodeAll(f)
	if err != nil {
		return nil, err
	}

	frames := make([]image.Image, len(g.Image))
	for i, frame := range g.Image {
		frames[i] = frame
	}

	return frames, nil
}
