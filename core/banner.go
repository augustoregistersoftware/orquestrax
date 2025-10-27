package core

import (
	"fmt"
	"strings"

	"github.com/fatih/color"
)

const (
	VERSION = "1.0.0"
)

func printLogo(s string) {
	for _, c := range s {
		d := string(c)
		switch string(c) {
		case "_":
			color.Set(color.FgWhite)
		case "\n":
			color.Unset()
		default:
			color.Set(color.FgHiBlack)
		}
		fmt.Print(d)
	}
	color.Unset()
}

func printUpdateName() {
	nameClr := color.New(color.FgHiWhite)
	txt := nameClr.Sprintf("               - --  Community Edition  -- -")
	fmt.Fprintf(color.Output, "%s", txt)
}

func printOneliner1() {
	handleClr := color.New(color.FgHiBlue)
	versionClr := color.New(color.FgGreen)
	textClr := color.New(color.FgHiBlack)
	spc := strings.Repeat(" ", 10-len(VERSION))
	txt := textClr.Sprintf("      by Augusto (") + handleClr.Sprintf("@augustoregistersoftware") + textClr.Sprintf(")") + spc + textClr.Sprintf("version ") + versionClr.Sprintf("%s", VERSION)
	fmt.Fprintf(color.Output, "%s", txt)
}

func Banner() {
	fmt.Println()
	printLogo(`
________                                       __                ____  ___
\_____  \_______  ________ __   ____   _______/  |_____________  \   \/  /
 /   |   \_  __ \/ ____/  |  \_/ __ \ /  ___/\   __\_  __ \__  \  \     / 
/    |    \  | \< <_|  |  |  /\  ___/ \___ \  |  |  |  | \// __ \_/     \ 
\_______  /__|   \__   |____/  \___  >____  > |__|  |__|  (____  /___/\  \
        \/          |__|           \/     \/                   \/      \_/
`)
	fmt.Println()
	printUpdateName()
	fmt.Println()
	printOneliner1()
	fmt.Println()
}
