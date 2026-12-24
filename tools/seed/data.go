package main

// The sample data. Everything here is made up but meant to hang together:
// each brand belongs to one of the sample accounts, its collaborators are
// other sample accounts, and its designs use its own colors and files.

// account is a sample member. They all share the seed password.
type account struct {
	Email   string
	Name    string
	Bio     string
	Private bool
}

// color is a named brand color, as the brands service takes it.
type color struct {
	Name string `json:"name"`
	Hex  string `json:"hex"`
}

// collaborator is a sample account invited to a brand.
type collaborator struct {
	Email string
	Role  string
}

// fileKind says how a sample file's content is made.
type fileKind int

const (
	// paletteFile is an SVG sheet of the brand's colors.
	paletteFile fileKind = iota
	// patternFile is a PNG pattern in the brand's colors.
	patternFile
	// textFile is plain text taken from the file's Text.
	textFile
)

// file is a sample file uploaded to a brand.
type file struct {
	Name string
	By   string
	Kind fileKind
	Text string
}

// layout picks one of the design builders in scene.go.
type layout int

const (
	storyLayout layout = iota
	squareLayout
	portraitLayout
	wideLayout
)

// design is a sample design. Its size comes from the layout.
type design struct {
	Name   string
	By     string
	Layout layout
	Title  string
	Body   string
	Footer string
	// Image is the name of one of the brand's files to place, or empty.
	Image string
	// Template, when set, publishes the design to the gallery.
	Template *template
}

// template is how a sample design is published to the gallery. Likes are the
// emails of the accounts that like it, added once when it is published.
type template struct {
	Title       string
	Category    string
	Description string
	Tags        []string
	Likes       []string
}

// loyalty is a sample loyalty card with the customers who have it.
type loyalty struct {
	By     string
	Name   string
	Reward string
	// Stamps is how many earn the reward.
	Stamps    int
	Terms     string
	Contact   string
	Operator  string
	Customers []customer
}

// customer is someone with the card: how many stamps they got at each visit,
// and how many of their rewards they have used since.
type customer struct {
	FirstName string
	Visits    []int
	Used      int
}

// brand is a sample brand with everything that hangs off it.
type brand struct {
	Name          string
	Short         string
	Owner         string
	Colors        []color
	Initials      string
	Description   []block
	Collaborators []collaborator
	Files         []file
	Designs       []design
	// Loyalty is the brand's loyalty card, nil for a brand without one.
	Loyalty *loyalty
}

// Indexes into brand.Colors that every sample brand follows, so the builders
// know which color is meant for what.
const (
	darkColor   = 0
	lightColor  = 1
	accentColor = 2
	extraColor  = 3
)

var accounts = []account{
	{
		Email: "sara.lindqvist@example.com",
		Name:  "Sara Lindqvist",
		Bio:   "Runs the roastery and the café at Northwind Coffee in Oslo.",
	},
	{
		Email: "mihai.popescu@example.com",
		Name:  "Mihai Popescu",
		Bio:   "Owns Lumen Cycling, a bike repair workshop in Cluj, and films the repairs.",
	},
	{
		Email:   "ioana.stan@example.com",
		Name:    "Ioana Stan",
		Bio:     "Bookseller at Harbor Books in Constanța. Plans the reading nights.",
		Private: true,
	},
	{
		Email:   "tom.becker@example.com",
		Name:    "Tom Becker",
		Bio:     "Illustrator in Berlin. Draws packaging, maps and posters for small shops.",
		Private: true,
	},
	{
		Email: "elena.radu@example.com",
		Name:  "Elena Radu",
		Bio:   "Freelance designer. Makes social posts, menus and signs for cafés and shops.",
	},
}

var brands = []brand{
	{
		Name:     "Northwind Coffee",
		Short:    "Coffee roasted in small batches in Oslo",
		Owner:    "sara.lindqvist@example.com",
		Initials: "N",
		Colors: []color{
			{Name: "Roast", Hex: "#5c3a21"},
			{Name: "Cream", Hex: "#f4ece1"},
			{Name: "Ember", Hex: "#c8743a"},
			{Name: "Fjord", Hex: "#2e4a62"},
		},
		Description: []block{
			heading("Who we are"),
			paragraph("Northwind Coffee is a small roastery and café in Oslo. We roast twice a week on a 15 kg drum roaster and sell the beans in the café and to a handful of restaurants nearby."),
			heading("How we sound"),
			bullet("Plain and warm. We talk about the coffee, the farms and the roast, not about ourselves."),
			bullet("Short sentences. A post should be read in the time it takes to pour a cup."),
			bullet("No coffee clichés. We never say \"liquid gold\" or \"fuel\"."),
			heading("Using the colors"),
			paragraph("Roast and Cream carry most layouts. Ember is for one highlight per piece. Fjord is for the winter menu only."),
		},
		Collaborators: []collaborator{
			{Email: "elena.radu@example.com", Role: "editor"},
			{Email: "tom.becker@example.com", Role: "viewer"},
		},
		Files: []file{
			{Name: "palette.svg", By: "sara.lindqvist@example.com", Kind: paletteFile},
			{Name: "pattern.png", By: "elena.radu@example.com", Kind: patternFile},
			{Name: "tone-of-voice.txt", By: "sara.lindqvist@example.com", Kind: textFile, Text: "Northwind Coffee, tone of voice\n\nWrite like you talk to a regular at the counter.\nName the farm and the country of every coffee.\nSay when it was roasted.\nOne idea per post.\n"},
			{Name: "autumn-menu.txt", By: "elena.radu@example.com", Kind: textFile, Text: "Autumn menu\n\nFilter of the week\nCortado\nCardamom bun\nOat flat white\nHot chocolate with Ember spice\n"},
		},
		Designs: []design{
			{Name: "Autumn roast, story", By: "elena.radu@example.com", Layout: storyLayout, Title: "Autumn roast", Body: "Washed coffees from Ethiopia and Colombia, roasted every Thursday", Footer: "Northwind Coffee, Oslo", Image: "pattern.png", Template: &template{Title: "Autumn roast story", Category: "story", Description: "A story for a seasonal coffee, with a pattern across the top and room for two lines about the roast.", Tags: []string{"coffee", "autumn", "seasonal"}, Likes: []string{"mihai.popescu@example.com", "ioana.stan@example.com", "tom.becker@example.com"}}},
			{Name: "Opening hours, square post", By: "sara.lindqvist@example.com", Layout: squareLayout, Title: "Open every day", Body: "Weekdays 7 to 18, weekends 9 to 17", Footer: "Northwind Coffee", Template: &template{Title: "Opening hours post", Category: "post", Description: "A square post for opening hours on a dark background, with one accent circle.", Tags: []string{"opening hours", "cafe"}, Likes: []string{"elena.radu@example.com"}}},
		},
		Loyalty: &loyalty{
			By:       "elena.radu@example.com",
			Name:     "Coffee card",
			Reward:   "A free filter coffee",
			Stamps:   8,
			Terms:    "One stamp for every coffee, also to take away.\nA reward can be used on any later visit.",
			Contact:  "Northwind Coffee, Oslo",
			Operator: "Northwind Coffee, Oslo (sample data)",
			Customers: []customer{
				{FirstName: "Ingrid", Visits: []int{1, 1, 1}},
				{FirstName: "Jonas", Visits: []int{2, 1, 2, 2}},
				{FirstName: "Maria", Visits: []int{2, 2, 2, 2, 1}},
				{FirstName: "Priya", Visits: []int{4, 4, 4, 4, 3}, Used: 1},
				{FirstName: "Sofie", Visits: []int{1}},
				{FirstName: "Ola"},
			},
		},
	},
	{
		Name:     "Lumen Cycling",
		Short:    "Bike repairs and servicing in Cluj",
		Owner:    "mihai.popescu@example.com",
		Initials: "L",
		Colors: []color{
			{Name: "Asphalt", Hex: "#29292b"},
			{Name: "Chalk", Hex: "#f2f2ee"},
			{Name: "Signal", Hex: "#e4572e"},
			{Name: "Moss", Hex: "#6a8d4e"},
		},
		Description: []block{
			heading("The workshop"),
			paragraph("Lumen Cycling repairs city bikes, road bikes and cargo bikes in a workshop in central Cluj. Most repairs are done the same day."),
			heading("What we post"),
			bullet("Short repair videos: one problem, one fix."),
			bullet("Seasonal service reminders in spring and autumn."),
			bullet("Photos of finished bikes, with the owner's permission."),
			heading("Colors"),
			paragraph("Asphalt and Chalk for the base. Signal marks the one thing to read first. Moss is used for anything about commuting."),
		},
		Collaborators: []collaborator{
			{Email: "elena.radu@example.com", Role: "editor"},
		},
		Files: []file{
			{Name: "palette.svg", By: "mihai.popescu@example.com", Kind: paletteFile},
			{Name: "pattern.png", By: "elena.radu@example.com", Kind: patternFile},
			{Name: "service-checklist.txt", By: "mihai.popescu@example.com", Kind: textFile, Text: "Spring service checklist\n\nBrakes: pads, cables, adjustment\nGears: indexing, chain wear\nWheels: true, spoke tension, tyres\nBearings: headset, bottom bracket, hubs\nFull clean and chain lube\n"},
		},
		Designs: []design{
			{Name: "Spring service, portrait post", By: "elena.radu@example.com", Layout: portraitLayout, Title: "Spring service", Body: "Brakes, gears, wheels and a full clean in one visit", Footer: "Lumen Cycling, Cluj", Image: "pattern.png", Template: &template{Title: "Seasonal service post", Category: "post", Description: "A portrait post with a light panel for an offer and a short line under it.", Tags: []string{"service", "spring", "seasonal"}, Likes: []string{"sara.lindqvist@example.com", "ioana.stan@example.com"}}},
			{Name: "Repair video cover", By: "mihai.popescu@example.com", Layout: wideLayout, Title: "Fixing a slipping chain", Body: "A worn chain and cassette, replaced in ten minutes", Footer: "Lumen Cycling", Template: &template{Title: "Video cover", Category: "banner", Description: "A wide cover for a how-to video, with the title on the left and a colored band on the right.", Tags: []string{"video", "how-to"}, Likes: []string{"elena.radu@example.com", "tom.becker@example.com"}}},
		},
	},
	{
		Name:     "Harbor Books",
		Short:    "An independent bookshop by the port in Constanța",
		Owner:    "ioana.stan@example.com",
		Initials: "H",
		Colors: []color{
			{Name: "Ink", Hex: "#1f2a44"},
			{Name: "Paper", Hex: "#faf7f0"},
			{Name: "Lighthouse", Hex: "#d9a441"},
			{Name: "Sea", Hex: "#4f7c8a"},
		},
		Description: []block{
			heading("The shop"),
			paragraph("Harbor Books sells new and second-hand books in Romanian and English, with a corner for children's books and a long table for reading nights."),
			heading("Reading nights"),
			paragraph("Every second Thursday a local author reads from a new book. Posters go up two weeks before, the story a day before."),
			heading("Style"),
			bullet("Ink on Paper for text, always."),
			bullet("Lighthouse only for dates and times."),
			bullet("Illustrations by Tom Becker, never stock photos."),
		},
		Collaborators: []collaborator{
			{Email: "tom.becker@example.com", Role: "editor"},
			{Email: "elena.radu@example.com", Role: "viewer"},
		},
		Files: []file{
			{Name: "palette.svg", By: "ioana.stan@example.com", Kind: paletteFile},
			{Name: "pattern.png", By: "tom.becker@example.com", Kind: patternFile},
			{Name: "reading-nights.txt", By: "ioana.stan@example.com", Kind: textFile, Text: "Reading nights\n\nEvery second Thursday at 19:00.\nDoors open at 18:30.\nFree entry, seats for 30 people.\n"},
		},
		Designs: []design{
			{Name: "Reading night, story", By: "tom.becker@example.com", Layout: storyLayout, Title: "Reading night", Body: "A local author reads from a new novel. Thursday at 19:00", Footer: "Harbor Books, Constanța", Image: "pattern.png", Template: &template{Title: "Event night story", Category: "story", Description: "A story announcing an evening event, with the date and time in the body.", Tags: []string{"event", "books"}, Likes: []string{"elena.radu@example.com"}}},
			{Name: "New arrivals, square post", By: "ioana.stan@example.com", Layout: squareLayout, Title: "New on the shelves", Body: "Fresh second-hand finds in Romanian and English", Footer: "Harbor Books"},
		},
	},
	{
		Name:     "Fieldnote Studio",
		Short:    "Illustration for packaging, maps and posters",
		Owner:    "tom.becker@example.com",
		Initials: "F",
		Colors: []color{
			{Name: "Graphite", Hex: "#222222"},
			{Name: "Linen", Hex: "#efe9df"},
			{Name: "Clay", Hex: "#c9826b"},
			{Name: "Sage", Hex: "#9bb59a"},
		},
		Description: []block{
			heading("About the studio"),
			paragraph("Fieldnote Studio is Tom Becker's illustration practice in Berlin. It draws packaging, illustrated maps and posters for small shops and cafés."),
			heading("Working together"),
			bullet("Every project starts with a one-page brief."),
			bullet("Two rounds of sketches, then the final artwork."),
			bullet("Files are delivered as SVG and PNG."),
		},
		Collaborators: []collaborator{
			{Email: "sara.lindqvist@example.com", Role: "viewer"},
		},
		Files: []file{
			{Name: "palette.svg", By: "tom.becker@example.com", Kind: paletteFile},
			{Name: "pattern.png", By: "tom.becker@example.com", Kind: patternFile},
			{Name: "project-brief.txt", By: "tom.becker@example.com", Kind: textFile, Text: "Project brief\n\nClient:\nWhat is being made:\nWhere it will be used:\nSizes:\nDeadline:\nReferences:\n"},
		},
		Designs: []design{
			{Name: "Portfolio cover", By: "tom.becker@example.com", Layout: wideLayout, Title: "Fieldnote Studio", Body: "Packaging, maps and posters, drawn by hand in Berlin", Footer: "Portfolio", Image: "pattern.png", Template: &template{Title: "Portfolio cover", Category: "presentation", Description: "The first slide of a portfolio, with the studio name, a short line and an image on the right.", Tags: []string{"portfolio", "illustration"}}},
		},
	},
}

// block is one BlockNote block of a brand description.
type block map[string]any

func heading(text string) block {
	return block{"type": "heading", "props": map[string]any{"level": 2}, "content": text}
}

func paragraph(text string) block {
	return block{"type": "paragraph", "content": text}
}

func bullet(text string) block {
	return block{"type": "bulletListItem", "content": text}
}
