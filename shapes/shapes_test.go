package main

import (
	"math"
	"testing"
)

const tolerance = 1e-10

func TestRectangleArea(t *testing.T) {
	rect := Rectangle{Width: 5.0, Height: 3.0}
	expected := 15.0
	result := rect.Area()
	
	if math.Abs(result-expected) > tolerance {
		t.Errorf("Rectangle Area() = %f, expected %f", result, expected)
	}
}

func TestRectanglePerimeter(t *testing.T) {
	rect := Rectangle{Width: 5.0, Height: 3.0}
	expected := 16.0
	result := rect.Perimeter()
	
	if math.Abs(result-expected) > tolerance {
		t.Errorf("Rectangle Perimeter() = %f, expected %f", result, expected)
	}
}

func TestRectangleScale(t *testing.T) {
	rect := Rectangle{Width: 5.0, Height: 3.0}
	factor := 2.0
	
	rect.Scale(factor)
	
	if math.Abs(rect.Width-10.0) > tolerance {
		t.Errorf("Rectangle Scale() Width = %f, expected %f", rect.Width, 10.0)
	}
	if math.Abs(rect.Height-6.0) > tolerance {
		t.Errorf("Rectangle Scale() Height = %f, expected %f", rect.Height, 6.0)
	}
}

func TestCircleArea(t *testing.T) {
	circle := Circle{Radius: 4.0}
	expected := math.Pi * 16.0
	result := circle.Area()
	
	if math.Abs(result-expected) > tolerance {
		t.Errorf("Circle Area() = %f, expected %f", result, expected)
	}
}

func TestCirclePerimeter(t *testing.T) {
	circle := Circle{Radius: 4.0}
	expected := 2 * math.Pi * 4.0
	result := circle.Perimeter()
	
	if math.Abs(result-expected) > tolerance {
		t.Errorf("Circle Perimeter() = %f, expected %f", result, expected)
	}
}

func TestCircleScale(t *testing.T) {
	circle := Circle{Radius: 4.0}
	factor := 0.5
	
	circle.Scale(factor)
	
	if math.Abs(circle.Radius-2.0) > tolerance {
		t.Errorf("Circle Scale() Radius = %f, expected %f", circle.Radius, 2.0)
	}
}

func TestTriangleArea(t *testing.T) {
	triangle := Triangle{Base: 6.0, Height: 4.0}
	expected := 12.0
	result := triangle.Area()
	
	if math.Abs(result-expected) > tolerance {
		t.Errorf("Triangle Area() = %f, expected %f", result, expected)
	}
}

func TestTrianglePerimeter(t *testing.T) {
	triangle := Triangle{Base: 6.0, Height: 4.0}
	expected := 18.0
	result := triangle.Perimeter()
	
	if math.Abs(result-expected) > tolerance {
		t.Errorf("Triangle Perimeter() = %f, expected %f", result, expected)
	}
}

func TestTriangleScale(t *testing.T) {
	triangle := Triangle{Base: 6.0, Height: 4.0}
	factor := 3.0
	
	triangle.Scale(factor)
	
	if math.Abs(triangle.Base-18.0) > tolerance {
		t.Errorf("Triangle Scale() Base = %f, expected %f", triangle.Base, 18.0)
	}
	if math.Abs(triangle.Height-12.0) > tolerance {
		t.Errorf("Triangle Scale() Height = %f, expected %f", triangle.Height, 12.0)
	}
}