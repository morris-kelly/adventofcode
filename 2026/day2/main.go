package main

import (
	"fmt"
	"slices"
)

const pathOrder string = "roygbv"

func main() {
	day2("obbvb", false)
	day2("roygbv", false)
	day2("vbgyor", false)
	day2("vvvvvv", false)
	day2("byvryoororyvbvrryrroyoovrrvvorroybryrvorbobyooyyrorvyvvovoboroyoyoyovobovorvyrorbovryvvoryrvyoorvroooyyvyyyrvobbovoyorrroobryovoborvrvyrororbvoryrvyyrrrbborovryvovbyoyryoyyyrobbovrbbyrrvovrooorvoooorovboorbrvbroorvyrbbyoyyyrrbvyyyryvyrovrbrbryrobbvbroovovvyoyyryyvbryvybororooryooyorrrorvyovooyyyryvobrrvyrvvoovoyvobobyvvybryrooryorbvryborbvbooorrrbyobovrroyoovroborrvbyyybbrobbrrvroovvoovororrbbbyoyyobobyryrbryryorvbvorvrvoybrryoorrryrvoooyyoyvrobroyoyvbyyryoryvobyobbyobvvybrrbrvvvorvyrrbyvoorbyyoroorvbyovooorrryborryboorbybybyrbobrorroyrryooyooyborrbbobooroyboroybvrorororrvrrrbooooyobryyvvoroovyboyrrbyyoyvyooborovrrvboobovryovovbrvororoobobbryorrybboborryyoryryrvrryoyobryrybbrobryryrrovyyryvvoorboroyrroyboovovorryrybboybooyboobboyrrrrooyrorvyrrvyrvvoooovrvrrbrobbryoyrrrvvorryorrrrvorbyyoobrrvrboobvoyoyrbooryrbvbrobvoyyyovyoorvvvyovroobryorvbborvyoyrryyorrvoboyooyobvbryorryrvbyororryrvyyobvrroroorroovryryvbyvroyyyvoyoyryoryoyrbrvryyvboyyorvrrovorryovbryoobboyryrrbvrbybbbooobbvobbrvyyovry", false)
	day2("rybryb", true)
}

func day2(input string, reorder bool) int {

	if reorder {
		// reorder the path to make it the longest it can be
		input = rearrange(input)
	}

	path := []rune(pathOrder)
	length := 0
	for _, char := range input {
		// find the next instance of char in path
		i := slices.Index(path, char)

		// if the new value is at the start of the path, treat it as if it were at the end
		if i == 0 {
			i = len(pathOrder)
		}
		length += i

		// reorder the path to move things before the found character to the end
		path = append(path[i:], path[:i]...)

	}
	fmt.Println(input, length)
	return length
}

func rearrange(input string) string {
	runes := []rune(input)
	_ = []rune(pathOrder)

	output := make([]rune, 0, len(runes))

	// for each input, check first if there is an equal character.
	// if yes, this goes to the start of the output to maximize the path length
	// if no, then find the next longest path character and place it accordingly
	for i, r := range runes {
		if i == 0 && slices.Contains(runes, 'r') {
			output = append([]rune{'r'}, output...)
			// delete one of the 'r' from the original runes slice
			index := slices.Index(runes, 'r')
			if index != -1 {
				runes = slices.Delete(runes, index, index)
			}
		} else {
			if slices.Contains(runes, r) {
				output = append([]rune{r}, output...)
			} else {

			}
		}

	}
	return string(output)
}
