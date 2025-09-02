package main

import "fmt"

// Interface

type Keyboard interface {
	Input()
}

// Structs (เหมือน Class)

type MechanicalKeyboard struct {
	SwitchType string
	Size       string
	OS         string
}

type NormalKeyboard struct {
	IsCanPress bool
}


// Methods ของ Keyboard

func (m MechanicalKeyboard) Input() {
	fmt.Println("Pressing the key on the mechanical keyboard:", m.SwitchType, m.Size, m.OS)
}

func (m NormalKeyboard) Input() {
	fmt.Println("Pressing the key on the normal keyboard")
}


// Car Struct (เหมือน Class Car)

type Car struct {
	make   string
	model  string
	color  string
	year   int
	speed  int
	engine bool
}


// Methods ของ Car

func (c *Car) startEngine() {
	if !c.engine {
		c.engine = true
		fmt.Println(c.make, c.model, "engine started.")
	} else {
		fmt.Println(c.make, c.model, "engine already running.")
	}
}

func (c *Car) accelerate() {
	if c.engine {
		c.speed += 10
		fmt.Println(c.make, c.model, "accelerated. Current speed:", c.speed, "km/h")
	} else {
		fmt.Println("Can't accelerate. Engine is off.")
	}
}

func (c *Car) brake() {
	if c.speed > 0 {
		c.speed -= 10
		fmt.Println(c.make, c.model, "braked. Current speed:", c.speed, "km/h")
	} else {
		fmt.Println(c.make, c.model, "is already stopped.")
	}
}

func (c *Car) stopEngine() {
	if c.engine {
		c.engine = false
		c.speed = 0
		fmt.Println(c.make, c.model, "engine stopped.")
	} else {
		fmt.Println(c.make, c.model, "engine already off.")
	}
}

func (c *Car) honkHorn() {
	fmt.Println(c.make, c.model, "honks: Beep Beep!")
}


// main

func main() {
	// ใช้งาน Keyboard
	mechanicalKeyboard := MechanicalKeyboard{
		SwitchType: "Akko Cream Yellow Magnetic Switch",
		Size:       "75%",
		OS:         "Windows,MacOS",
	}

	normalKeyboard := NormalKeyboard{
		IsCanPress: true,
	}

	mechanicalKeyboard.Input()
	normalKeyboard.Input()

	// ใช้งาน Car
	myCar := Car{make: "Honda", model: "Civic", color: "Red", year: 2023, speed: 0}
	yourCar := Car{make: "Toyota", model: "Corolla", color: "White", year: 2022, speed: 0}

	myCar.startEngine()
	myCar.accelerate()
	myCar.honkHorn()
	myCar.brake()
	myCar.stopEngine()

	fmt.Println("-----")

	yourCar.startEngine()
	yourCar.accelerate()
	yourCar.brake()
	yourCar.stopEngine()
}
