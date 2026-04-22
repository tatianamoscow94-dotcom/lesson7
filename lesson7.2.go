package main

import "fmt"

func addCity(cities []string, newCity string) []string {
	for _, c := range cities {
		if c == newCity {
			fmt.Printf("Город \"%s\" уже есть в списке.\n", newCity)
			return cities

		}
	}
	return append(cities, newCity)
}

func removeCity(cities []string, cityToRemove string) []string {
	for i, c := range cities {

		if c == cityToRemove {
			return append(cities[:i], cities[i+1:]...)
		}
	}

	fmt.Printf(" Город \"%s\" не найден для удаления.\n", cityToRemove)
	return cities
}

func searchCity(cities []string, cityToFind string) bool {
	for _, c := range cities {
		if c == cityToFind {
			return true
		}
	}
	return false

}

func main() {

	cities := []string{"Анадырь", "Санкт-Петербург", "Казань"}

	fmt.Println("Изначально:", cities)

	cities = addCity(cities, "Новосибирск")

	fmt.Println("После добавления:", cities)

	cities = addCity(cities, "Казань")

	fmt.Println("\n Поиск:")
	if searchCity(cities, "Казань") {

		fmt.Println("Город \"Казань\" найден!")
	} else {
		fmt.Println("Город не найден.")

	}

	cities = removeCity(cities, "Санкт-Петербург")
	fmt.Println(" После удаления:", cities)
	cities = removeCity(cities, "Реутов")
}
