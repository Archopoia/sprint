package sprint

type Circle struct {
	Radius - Float
	Diameter - Float
	Area - Float
	Perimeter - Float
}

func GetCircle(r float32) Circle {

    return Circle{
        Radius:    r,
        Diameter:    2*r,
        Area: 3.14*r,
		Permieter 2*3.14*r,
    }
}

