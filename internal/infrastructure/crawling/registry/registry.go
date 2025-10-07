package registry

import (
	"fmt"
	"strings"
)

type DatasetURLs struct {
	Residential string
	Commercial  string
}

type BinInfoURLs struct {
	GeneralWaste string
	Recycling    string
	GreenCompost string
	HardRubbish  string
}

type CouncilResources struct {
	ID      string
	Name    string
	State   string
	Dataset DatasetURLs
	BinInfo BinInfoURLs
}

var councils = map[string]CouncilResources{
	"alpine-shire": {ID: "alpine-shire", Name: "Alpine Shire", State: "VIC"},
	"ararat-rural-city": {ID: "ararat-rural-city", Name: "Ararat Rural City", State: "VIC"},
	"ballarat-city": {ID: "ballarat-city", Name: "Ballarat City", State: "VIC"},
	"banyule-city": {ID: "banyule-city", Name: "Banyule City", State: "VIC"},
	"bass-coast-shire": {ID: "bass-coast-shire", Name: "Bass Coast Shire", State: "VIC"},
	"baw-baw-shire": {ID: "baw-baw-shire", Name: "Baw Baw Shire", State: "VIC"},
	"bayside-city": {ID: "bayside-city", Name: "Bayside City", State: "VIC"},
	"benalla-rural-city": {ID: "benalla-rural-city", Name: "Benalla Rural City", State: "VIC"},
	"greater-bendigo-city": {ID: "greater-bendigo-city", Name: "Greater Bendigo City", State: "VIC"},
	"boroondara-city": {ID: "boroondara-city", Name: "Boroondara City", State: "VIC"},
	"brimbank-city": {ID: "brimbank-city", Name: "Brimbank City", State: "VIC"},
	"buloke-shire": {ID: "buloke-shire", Name: "Buloke Shire", State: "VIC"},
	"campaspe-shire": {ID: "campaspe-shire", Name: "Campaspe Shire", State: "VIC"},
	"cardinia-shire": {ID: "cardinia-shire", Name: "Cardinia Shire", State: "VIC"},
	"casey-city": {ID: "casey-city", Name: "Casey City", State: "VIC"},
	"central-goldfields-shire": {ID: "central-goldfields-shire", Name: "Central Goldfields Shire", State: "VIC"},
	"colac-otway-shire": {ID: "colac-otway-shire", Name: "Colac Otway Shire", State: "VIC"},
	"corangamite-shire": {ID: "corangamite-shire", Name: "Corangamite Shire", State: "VIC"},
	"darebin-city": {ID: "darebin-city", Name: "Darebin City", State: "VIC"},
	"east-gippsland-shire": {ID: "east-gippsland-shire", Name: "East Gippsland Shire", State: "VIC"},
	"frankston-city": {ID: "frankston-city", Name: "Frankston City", State: "VIC"},
	"gannawarra-shire": {ID: "gannawarra-shire", Name: "Gannawarra Shire", State: "VIC"},
	"glen-eira": {
		ID:    "glen-eira",
		Name:  "Glen Eira City",
		State: "VIC",
		Dataset: DatasetURLs{
			Residential: "https://connect.pozi.com/userdata/gleneira-publisher/Council-Facilities-and-Services/Residential_Bin_Collection.json",
			Commercial:  "https://connect.pozi.com/userdata/gleneira-publisher/Council-Facilities-and-Services/Commercial_Bin_Collection_Regions.json",
		},
		BinInfo: BinInfoURLs{
			GeneralWaste: "https://www.gleneira.vic.gov.au/services/rubbish-and-recycling/rubbish-or-recyclable-our-a-z-guide/general-waste-bin-red-lid",
			Recycling:    "https://www.gleneira.vic.gov.au/services/rubbish-and-recycling/rubbish-or-recyclable-our-a-z-guide/recycling-bin-yellow-lid",
			GreenCompost: "https://www.gleneira.vic.gov.au/services/rubbish-and-recycling/rubbish-or-recyclable-our-a-z-guide/green-compost-bin-lime-green-lid",
			HardRubbish:  "https://www.gleneira.vic.gov.au/services/rubbish-and-recycling/hard-rubbish-branches-and-cardboard",
		},
	},
	"glenelg-shire": {ID: "glenelg-shire", Name: "Glenelg Shire", State: "VIC"},
	"golden-plains-shire": {ID: "golden-plains-shire", Name: "Golden Plains Shire", State: "VIC"},
	"greater-dandenong-city": {ID: "greater-dandenong-city", Name: "Greater Dandenong City", State: "VIC"},
	"greater-geelong-city": {ID: "greater-geelong-city", Name: "Greater Geelong City", State: "VIC"},
	"greater-shepparton-city": {ID: "greater-shepparton-city", Name: "Greater Shepparton City", State: "VIC"},
	"hepburn-shire": {ID: "hepburn-shire", Name: "Hepburn Shire", State: "VIC"},
	"hindmarsh-shire": {ID: "hindmarsh-shire", Name: "Hindmarsh Shire", State: "VIC"},
	"hobsons-bay-city": {ID: "hobsons-bay-city", Name: "Hobsons Bay City", State: "VIC"},
	"horsham-rural-city": {ID: "horsham-rural-city", Name: "Horsham Rural City", State: "VIC"},
	"hume-city": {ID: "hume-city", Name: "Hume City", State: "VIC"},
	"indigo-shire": {ID: "indigo-shire", Name: "Indigo Shire", State: "VIC"},
	"kingston-city": {ID: "kingston-city", Name: "Kingston City", State: "VIC"},
	"knox-city": {ID: "knox-city", Name: "Knox City", State: "VIC"},
	"latrobe-city": {ID: "latrobe-city", Name: "Latrobe City", State: "VIC"},
	"loddon-shire": {ID: "loddon-shire", Name: "Loddon Shire", State: "VIC"},
	"macedon-ranges-shire": {ID: "macedon-ranges-shire", Name: "Macedon Ranges Shire", State: "VIC"},
	"manningham-city": {ID: "manningham-city", Name: "Manningham City", State: "VIC"},
	"mansfield-shire": {ID: "mansfield-shire", Name: "Mansfield Shire", State: "VIC"},
	"maribyrnong-city": {ID: "maribyrnong-city", Name: "Maribyrnong City", State: "VIC"},
	"maroondah-city": {ID: "maroondah-city", Name: "Maroondah City", State: "VIC"},
	"melbourne-city": {ID: "melbourne-city", Name: "Melbourne City", State: "VIC"},
	"melton-city": {ID: "melton-city", Name: "Melton City", State: "VIC"},
	"merri-bek-city": {ID: "merri-bek-city", Name: "Merri-bek City", State: "VIC"},
	"mildura-rural-city": {ID: "mildura-rural-city", Name: "Mildura Rural City", State: "VIC"},
	"mitchell-shire": {ID: "mitchell-shire", Name: "Mitchell Shire", State: "VIC"},
	"moira-shire": {ID: "moira-shire", Name: "Moira Shire", State: "VIC"},
	"monash-city": {ID: "monash-city", Name: "Monash City", State: "VIC"},
	"moonee-valley-city": {ID: "moonee-valley-city", Name: "Moonee Valley City", State: "VIC"},
	"moorabool-shire": {ID: "moorabool-shire", Name: "Moorabool Shire", State: "VIC"},
	"mornington-peninsula-shire": {ID: "mornington-peninsula-shire", Name: "Mornington Peninsula Shire", State: "VIC"},
	"mount-alexander-shire": {ID: "mount-alexander-shire", Name: "Mount Alexander Shire", State: "VIC"},
	"moyne-shire": {ID: "moyne-shire", Name: "Moyne Shire", State: "VIC"},
	"murrindindi-shire": {ID: "murrindindi-shire", Name: "Murrindindi Shire", State: "VIC"},
	"nillumbik-shire": {ID: "nillumbik-shire", Name: "Nillumbik Shire", State: "VIC"},
	"northern-grampians-shire": {ID: "northern-grampians-shire", Name: "Northern Grampians Shire", State: "VIC"},
	"port-phillip-city": {ID: "port-phillip-city", Name: "Port Phillip City", State: "VIC"},
	"pyrenees-shire": {ID: "pyrenees-shire", Name: "Pyrenees Shire", State: "VIC"},
	"queenscliffe-borough": {ID: "queenscliffe-borough", Name: "Borough of Queenscliffe", State: "VIC"},
	"south-gippsland-shire": {ID: "south-gippsland-shire", Name: "South Gippsland Shire", State: "VIC"},
	"southern-grampians-shire": {ID: "southern-grampians-shire", Name: "Southern Grampians Shire", State: "VIC"},
	"stonnington-city": {ID: "stonnington-city", Name: "Stonnington City", State: "VIC"},
	"strathbogie-shire": {ID: "strathbogie-shire", Name: "Strathbogie Shire", State: "VIC"},
	"surf-coast-shire": {ID: "surf-coast-shire", Name: "Surf Coast Shire", State: "VIC"},
	"swan-hill-rural-city": {ID: "swan-hill-rural-city", Name: "Swan Hill Rural City", State: "VIC"},
	"towong-shire": {ID: "towong-shire", Name: "Towong Shire", State: "VIC"},
	"wangaratta-rural-city": {ID: "wangaratta-rural-city", Name: "Wangaratta Rural City", State: "VIC"},
	"warrnambool-city": {ID: "warrnambool-city", Name: "Warrnambool City", State: "VIC"},
	"wellington-shire": {ID: "wellington-shire", Name: "Wellington Shire", State: "VIC"},
	"west-wimmera-shire": {ID: "west-wimmera-shire", Name: "West Wimmera Shire", State: "VIC"},
	"whitehorse-city": {ID: "whitehorse-city", Name: "Whitehorse City", State: "VIC"},
	"whittlesea-city": {ID: "whittlesea-city", Name: "Whittlesea City", State: "VIC"},
	"wodonga-city": {ID: "wodonga-city", Name: "Wodonga City", State: "VIC"},
	"wyndham-city": {ID: "wyndham-city", Name: "Wyndham City", State: "VIC"},
	"yarra-city": {ID: "yarra-city", Name: "Yarra City", State: "VIC"},
	"yarra-ranges-shire": {ID: "yarra-ranges-shire", Name: "Yarra Ranges Shire", State: "VIC"},
	"yarriambiack-shire": {ID: "yarriambiack-shire", Name: "Yarriambiack Shire", State: "VIC"},
}

func GetCouncil(id string) (CouncilResources, bool) {
	res, ok := councils[id]
	return res, ok
}

func MustCouncil(id string) CouncilResources {
	res, ok := GetCouncil(id)
	if !ok {
		panic(fmt.Sprintf("registry: unknown council id %q", id))
	}
	return res
}

func AllCouncils() []CouncilResources {
	values := make([]CouncilResources, 0, len(councils))
	for _, res := range councils {
		values = append(values, res)
	}
	return values
}

func JoinDatasetSources(ds DatasetURLs) string {
	sources := make([]string, 0, 2)
	if ds.Residential != "" {
		sources = append(sources, ds.Residential)
	}
	if ds.Commercial != "" {
		sources = append(sources, ds.Commercial)
	}
	return strings.Join(sources, ",")
}

// TODO: populate dataset and bin information URLs for remaining councils as data becomes available.
