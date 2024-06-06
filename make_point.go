package sprint


// Define the Point structure with its data
type Point struct {
    X    float32
    Y    float32
    Text string
}

// MakePoint returns Point
func MakePoint(x, y float32, text string) Point {
    return Point{
        X:    x,
        Y:    y,
        Text: text,
    }
}
