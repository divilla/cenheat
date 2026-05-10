package main

import "fmt"

func main() {
	fmt.Println("Hello World")
}

var state struct {
	onOffOut      bool
	onOffIn       bool
	airInBoilerIn bool
	heaterBreakIn bool
	alarmOut      bool
}

var heaterState struct {
	heaterPumpOnOffOut bool
	heaterSetPointOut  float64
	heaterCurrentOut   [3]float64
	heaterCurrentIn    [3]float64
}

var boilerState struct {
	pumpOnOffOut  bool
	temperatureIn float64
}

// Frontend

var frontendState struct {
	alarmSafetyThermostat bool
}
