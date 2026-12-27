package main

import "fmt"

type Code struct {
	ID, Disc, Title, Cat, Note string
	Lines                      []string
}

// slots : une ligne de 16 bits pour chacun des 16 joueurs (pas de 12 octets).
func slots(start uint32, val string) (out []string) {
	for i := uint32(0); i < 16; i++ {
		out = append(out, fmt.Sprintf("%08X %s", start+12*i, val))
	}
	return
}

// Codes publiés sur le forum WiiRD (wiird.gamehacking.org), sujets 9822, 9769 et 8638.
var codes = []Code{
	{"s13chars", "S5SJHF", "Tous les personnages", "100 %", "", []string{
		"04526128 FFFFFF00", "0252612C 0009FFFF", "04526140 FDE003FF", "04526144 FFFFFFFF", "04526148 1FA3FFFF",
		"0452614C FFF00000", "04526150 FFFFFFFF", "04526154 FFFEFFEF", "04526158 07CF0000"}},
	{"s13hissatsu", "S5SJHF", "Toutes les super-techniques", "100 %", "Signalé comme expérimental par son auteur.", []string{"02526220 001FFFFF"}},
	{"s13money", "S5SJHF", "Argent au maximum", "Objets et boutique", "Pour acheter ce que tu veux en boutique.", []string{"045262DC 05F5E0FF"}},
	{"s13tp", "S5SJHF", "PT bloqués à 100 (joueur 1)", "Match", "", slots(0x027ACC2E, "00000064")},
	{"s13light", "S5SJHF", "Jauge éclair au max (joueur 1)", "Match", "", slots(0x027ACC2C, "000000C8")},
	{"s13fire", "S5SJHF", "Jauge de feu au max (joueur 1)", "Match", "", []string{"047ACDAC 000000C8", "047ACDB0 43480000"}},
	{"s1chars", "STQP01", "Tous les personnages secrets", "100 % (partiel)", "Version européenne uniquement.", []string{"C216D6D0 00000002", "3800FFFF 9003001C", "60000000 00000000"}},
	{"s1money", "STQJHF", "Argent au maximum", "Objets et boutique", "Version japonaise uniquement.", []string{"0447F0D4 05F5E0FF"}},
}
