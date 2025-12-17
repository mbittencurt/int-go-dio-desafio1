//Criar um programa onde converta o valor de ebulição da água de ºK para ºC

package main

import "fmt"

const tempK = 373.15

func main(){

	K := tempK
	C := K - 273.15

	fmt.Printf("A temperatura de ebulição da água em ºK é igual a: %g e em ºC é igual a: %g", K, C)
}