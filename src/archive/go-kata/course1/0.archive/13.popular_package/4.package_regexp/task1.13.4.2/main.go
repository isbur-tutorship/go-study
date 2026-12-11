package main

import "regexp"

func main() {}

type Ad struct {
    Title       string
    Описание string
}

func censorAds(ads []Ad, censor map[string]string) []Ad {

    censorRegExp := make(map[*regexp.Regexp]string, len(censor))
    for key, value := range censor {
        re := regexp.MustCompile(`(?i)` + key)
        censorRegExp[re] = value
    }
    
    censoredAds := make([]Ad, len(ads))
    for i, ad := range ads {
        censoredAds[i] = Ad{
            Title:    censorString(ad.Title, censorRegExp),
            Описание: censorString(ad.Описание, censorRegExp),
        }
    }
    
    return censoredAds
}

func censorString(s string, censor map[*regexp.Regexp]string) string {
    for re, target := range censor {
        s = re.ReplaceAllString(s, target)
    }
    return s
}