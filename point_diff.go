package sprint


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


// PointDiff returns the Point that is further ahead in the X/Y coordinates. If they are equal, it returns either.
func PointDiff(p1, p2 Point) Point {
    // Compare the X coordinates first; if equal, compare the Y coordinates
    if p1.X > p2.X || p1.Y > p2.Y {
        return p1 // Return p1 if it is further ahead in the X/Y coordinates
    }
    return p2 // Return p2 otherwise
}