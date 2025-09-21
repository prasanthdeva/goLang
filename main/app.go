package main

import (
	"fmt"
	"my-application/calculator"
)

//func greet(language string) string {

// 8

/*	greetings := map[string]string{
	"en": "hello universe!",
	"es": "¡hola universo!",
	"fr": "bonjour l'univers!",
}*/

/*	if greetings, ok := greetings[strings.ToLower(language)]; ok {
		return greetings
	}

	return fmt.Sprintf("Sorry, I don't speak %s", language)*/

//langCode := strings.ToLower(language)
//Switch statement
/*	switch strings.ToLower(langCode) {
	case "en":
		return "hello universe!"
	case "es":
		return "¡hola universo!"
	case "fr":
		return "bonjour l'univers!"
	default:
		return fmt.Sprintf("Sorry, I don't speak %s", language)
	}
*/

//if block
/*	if langCode == "en" {
		return "hello universe!"
	} else if langCode == "es" {
		return "¡hola universo!"
	} else if langCode == "fr" {
		return "bonjour l'univers!"
	} else {
		return fmt.Sprintf("Sorry, I don't speak %s", language)
	}
*/

//}

func main() {

	fmt.Printf("PI:")

	take := calculator.Power(2, 3)

	fmt.Printf("%d", take)
	// calculator.Power(2, 3)
	//greetStr := greet("es")

	//fmt.Println(greetStr)
}
