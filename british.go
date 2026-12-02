package main

// British spellings in typed answers. The word list uses American
// spellings only, so a complete answer never needs a British one, but a
// typed British spelling ("colour") counts the same as the American one
// ("color").

import "strings"

// britishWords are British spellings that the suffix rules in american
// don't cover, each with its American spelling.
var britishWords = map[string]string{
	"aeroplane": "airplane", "aeroplanes": "airplanes",
	"aluminium": "aluminum",
	"analogue":  "analog", "catalogue": "catalog", "dialogue": "dialog",
	"cancelled": "canceled", "cancelling": "canceling",
	"cheque": "check", "cheques": "checks",
	"counsellor": "counselor",
	"defence":    "defense", "offence": "offense",
	"licence": "license", "pretence": "pretense",
	"draught": "draft",
	"enrol":   "enroll", "enrolment": "enrollment",
	"fuelled": "fueled",
	"fulfil":  "fulfill", "fulfils": "fulfills", "fulfilment": "fulfillment",
	"grey": "gray", "greys": "grays",
	"jeweller": "jeweler", "jewellery": "jewelry",
	"kerb":     "curb",
	"labelled": "labeled", "levelled": "leveled", "modelling": "modeling",
	"manoeuvre":  "maneuver",
	"marvellous": "marvelous",
	"mould":      "mold",
	"mum":        "mom", "mummy": "mommy",
	"plough":   "plow",
	"practise": "practice", "practised": "practiced", "practising": "practicing",
	"programme": "program", "programmes": "programs",
	"pyjamas":    "pajamas",
	"quarrelled": "quarreled", "signalled": "signaled",
	"sceptic": "skeptic", "sceptical": "skeptical",
	"skilful": "skillful", "wilful": "willful",
	"storey": "story", "storeys": "stories",
	"travelled": "traveled", "travelling": "traveling",
	"traveller": "traveler", "travellers": "travelers",
	"tyre": "tire", "tyres": "tires",
}

// notBritishOur are words ending in "our" that are spelled the same in
// American English, so "four" never becomes "for".
var notBritishOur = map[string]bool{
	"our": true, "hour": true, "four": true, "your": true, "pour": true,
	"tour": true, "sour": true, "flour": true, "dour": true, "scour": true,
	"devour": true, "contour": true, "detour": true, "velour": true,
}

// american returns a typed meaning with British spellings changed to
// American: "colour" to "color", "centre" to "center", "organise" to
// "organize", "grey" to "gray". Words it doesn't know are left alone.
func american(s string) string {
	words := strings.Fields(s)
	for i, w := range words {
		words[i] = americanWord(w)
	}
	return strings.Join(words, " ")
}

func americanWord(w string) string {
	if a, ok := britishWords[w]; ok {
		return a
	}
	// -our: colour, colours, coloured, colourful, favourite, neighbouring
	for _, suffix := range []string{"ourable", "ourably", "ourite", "ourites", "ouring",
		"ourful", "ourless", "oured", "ourer", "ourers", "ours", "our"} {
		if stem, ok := strings.CutSuffix(w, suffix); ok && len(stem) >= 2 {
			if notBritishOur[stem+"our"] {
				return w
			}
			return stem + "or" + suffix[3:]
		}
	}
	// -tre, -bre: centre, theatres, kilometre, fibre
	for _, suffix := range []string{"tres", "tre", "bres", "bre"} {
		if stem, ok := strings.CutSuffix(w, suffix); ok && len(stem) >= 2 {
			return stem + suffix[:1] + "er" + suffix[3:]
		}
	}
	// -ise, -yse: organise, organised, realising, organisation, analyse
	for _, suffix := range []string{"isations", "isation", "ising", "ised", "ises", "iser", "isers", "ise",
		"ysing", "ysed", "yse"} {
		if stem, ok := strings.CutSuffix(w, suffix); ok && len(stem) >= 3 {
			return stem + suffix[:1] + "z" + suffix[2:]
		}
	}
	return w
}
