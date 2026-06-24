package main

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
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
	genCmd.Flags().StringVarP(&colorData, "color", "c", ":noise-grey", "The color data to use for the image, can be either a path or one of :noise-grey, :noise-rgb, :noise-bw")
	genCmd.Flags().StringVarP(&depthData, "depth", "d", ":circle", "The depth data to use for the image, can be either a path or one of :circle, :square")
	genCmd.Flags().StringVarP(&outputPath, "output", "o", "./stereogram.png", "The output path of the generated stereogram, can be a .png or .gif (png must have only one-frame inputs)")
	genCmd.Flags().IntVarP(&hintDx, "hint-x", "x", 0, "Hint for the x dimension of the output, do not need to specify if it can be inferred")
	genCmd.Flags().IntVarP(&hintDy, "hint-y", "y", 0, "Hint for the y dimension of the output, do not need to specify if it can be inferred")
	genCmd.Flags().IntVarP(&hintDt, "hint-t", "t", 1, "Hint for the t dimension of the output, do not need to specify if it can be inferred")
	genCmd.Flags().IntVarP(&hintDr, "hint-r", "r", 0, "Hint for the repeat dimension of the output, do not need to specify if it can be inferred")
	genCmd.Flags().IntVarP(&pixelShift, "pixel-shift", "p", 8, "How far at maximum can a pixel be moved")
	genCmd.Flags().BoolVarP(&invertDepth, "invert", "i", false, "Should the depth map be inverted")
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
	f, err := os.Open(depthData)
	if err != nil {
		return err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return err
	}
	constraints.DepthWidth = img.Bounds().Dx()
	constraints.DepthHeight = img.Bounds().Dy()
	constraints.DepthFrames = 1
	return nil
}

func setColorValues(constraints *stereogram.DimensionsConstraints) error {
	if strings.HasPrefix(colorData, ":") {
		return nil
	}
	f, err := os.Open(colorData)
	if err != nil {
		return err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return err
	}
	constraints.ColorWidth = img.Bounds().Dx()
	constraints.ColorHeight = img.Bounds().Dy()
	constraints.ColorFrames = 1
	return nil
}

func loadColor(instructions stereogram.TilingInstructions) (stereogram.Source[color.Color], error) {
	var src stereogram.Source[color.Color]
	var err error
	if strings.HasPrefix(colorData, ":") {
		switch colorData {
		case ":noise-rgb":
			src, err = stereogram.NewRandomPixelsSource(instructions.ResultingDimensions.Period, instructions.ResultingDimensions.Height, instructions.ResultingDimensions.Frames, stereogram.FillFullColor)
		case ":noise-grey", ":noise-gray":
			src, err = stereogram.NewRandomPixelsSource(instructions.ResultingDimensions.Period, instructions.ResultingDimensions.Height, instructions.ResultingDimensions.Frames, stereogram.FillGreyscale)
		case ":noise-bw":
			src, err = stereogram.NewRandomPixelsSource(instructions.ResultingDimensions.Period, instructions.ResultingDimensions.Height, instructions.ResultingDimensions.Frames, stereogram.FillBlandAndWhite)
		default:
			err = fmt.Errorf("unrecognised type of generated color map: %v", colorData)
		}
		if err != nil {
			return nil, err
		}
	} else {
		f, err := os.Open(colorData)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		img, _, err := image.Decode(f)
		if err != nil {
			return nil, err
		}
		src, err = stereogram.NewImagesSource(img)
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
		f, err := os.Open(depthData)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		img, _, err := image.Decode(f)
		if err != nil {
			return nil, err
		}
		srcColor, err := stereogram.NewImagesSource(img)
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
	if len(frames) != 1 {
		return errors.New("can only support 1 frame export at the moment")
	}
	f, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer f.Close()
	err = png.Encode(f, frames[0])
	if err != nil {
		return err
	}
	return nil
}
