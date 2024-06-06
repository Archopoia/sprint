package sprint


// Point struct definition with three fields: X, Y, and Text
type Point struct {
    X    float32
    Y    float32
    Text string
}

// PointDiff returns the Point that is further ahead in the X/Y coordinates. If they are equal, it returns either.
func PointDiff(p1, p2 Point) Point {
    // Compare the X coordinates first; if equal, compare the Y coordinates
    if p1.X > p2.X || p1.Y > p2.Y {
        return p1 // Return p1 if it is further ahead in the X/Y coordinates
    }
    return p2 // Return p2 otherwise
}