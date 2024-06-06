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

// MakePoint returns a newly created Point struct with fields filled from the parameters provided
func MakePoint(x, y float32, text string) Point {
    // Initialize a new Point struct using the struct literal syntax
    return Point{
        X:    x,    // Set the X field to the value of the x parameter
        Y:    y,    // Set the Y field to the value of the y parameter
        Text: text, // Set the Text field to the value of the text parameter
    }
}


// PointText returns a new Point with the text formatted as "Text at (X, Y)"
func PointText(p Point) Point {
    formattedText := fmt.Sprintf("Text at (%.2f, %.2f)", p.X, p.Y)
    return Point{
        X:    p.X,
        Y:    p.Y,
        Text: formattedText,
    }
}