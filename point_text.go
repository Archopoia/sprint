package sprint


import (
	"fmt"
)

// Point struct definition with three fields: X, Y, and Text
type Point struct {
    X    float32
    Y    float32
    Text string
}

// PointText returns a new Point with the text formatted as "Text at (X, Y)"
func PointText(p Point) Point {
    // Format the text with full precision for the coordinates
    formattedText := fmt.Sprintf("Text at (%f, %f)", p.X, p.Y)

    // Return a new Point with the same X and Y values, but with the formatted Text
    return Point{
        X:    p.X,    // Copy the X value from the input Point
        Y:    p.Y,    // Copy the Y value from the input Point
        Text: formattedText, // Set the formatted Text
    }
}