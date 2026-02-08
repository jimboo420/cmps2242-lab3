package main

import "fmt"

func main() {
	fmt.Println("=== Shapes Demonstration ===")
	
	rect := Rectangle{Width: 5.0, Height: 3.0}
	circle := Circle{Radius: 4.0}
	triangle := Triangle{Base: 6.0, Height: 4.0}
	
	fmt.Println("\n--- Initial Shapes ---")
	
	fmt.Printf("Rectangle: Width=%.2f, Height=%.2f\n", rect.Width, rect.Height)
	fmt.Printf("Area: %.2f\n", rect.Area())
	fmt.Printf("Perimeter: %.2f\n", rect.Perimeter())
	
	fmt.Printf("\nCircle: Radius=%.2f\n", circle.Radius)
	fmt.Printf("Area: %.2f\n", circle.Area())
	fmt.Printf("Perimeter: %.2f\n", circle.Perimeter())
	
	fmt.Printf("\nTriangle: Base=%.2f, Height=%.2f\n", triangle.Base, triangle.Height)
	fmt.Printf("Area: %.2f\n", triangle.Area())
	fmt.Printf("Perimeter: %.2f\n", triangle.Perimeter())
	
	fmt.Println("\n--- After Scaling Rectangle by 2.0 ---")
	rect.Scale(2.0)
	fmt.Printf("Rectangle: Width=%.2f, Height=%.2f\n", rect.Width, rect.Height)
	fmt.Printf("Area: %.2f\n", rect.Area())
	fmt.Printf("Perimeter: %.2f\n", rect.Perimeter())
	
	fmt.Println("\n--- After Scaling Circle by 0.5 ---")
	circle.Scale(0.5)
	fmt.Printf("Circle: Radius=%.2f\n", circle.Radius)
	fmt.Printf("Area: %.2f\n", circle.Area())
	fmt.Printf("Perimeter: %.2f\n", circle.Perimeter())
}