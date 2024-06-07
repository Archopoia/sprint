package sprint


// Define the Point structure with its data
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