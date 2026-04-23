package operations

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
)

// Field describes a single URL parameter, matching the JS operations' `fields`
// array. The pair is serialised under `/operations` so API consumers can
// introspect each endpoint.
type Field struct {
	Name  string `json:"name"`
	Field string `json:"field"`
}

// OutputFunc mirrors the JS `output(req, res, message, subtitle)` contract:
// it hands the rendered payload off to the filter chain.
type OutputFunc func(c *gin.Context, message, subtitle string)

// Operation bundles the metadata the server needs to register a route and the
// generator that produces the response payload. Generate intentionally returns
// (message, subtitle) rather than writing to the response so the filter chain
// owns the rendering step.
type Operation struct {
	Name     string
	URL      string
	Fields   []Field
	Generate func(c *gin.Context, version string) (message, subtitle string)
}

// Descriptor is the JSON shape served from /operations; it omits the generator
// function so the response matches the JS version byte-for-byte.
type Descriptor struct {
	Name   string  `json:"name"`
	URL    string  `json:"url"`
	Fields []Field `json:"fields"`
}

// Descriptors projects every Operation down to its JSON-safe descriptor.
func Descriptors(ops []*Operation) []Descriptor {
	out := make([]Descriptor, 0, len(ops))
	for _, op := range ops {
		out = append(out, Descriptor{Name: op.Name, URL: op.URL, Fields: op.Fields})
	}
	return out
}

// fromField is a shared convenience for the most common operation shape: a
// one-liner message plus a "- <from>" subtitle.
func fromField() Field {
	return Field{Name: "From", Field: "from"}
}

func nameField() Field {
	return Field{Name: "Name", Field: "name"}
}

func subtitleFrom(c *gin.Context) string {
	return "- " + c.Param("from")
}

// All returns the full set of FOAAS operations, ported one-to-one from the JS
// implementation in foaas/lib/operations. Ordering here is alphabetical to make
// the /operations output stable and easy to diff against the JS version.
func All() []*Operation {
	ops := make([]*Operation, 0, 102)

	ops = append(ops,
		&Operation{
			Name:   "Absolutely fucking not",
			URL:    "/absolutely/:company/:from",
			Fields: []Field{{Name: "Company", Field: "company"}, fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("Absolutely fucking Not, %s, No Fucking Way!", c.Param("company")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Who the fuck are you anyway",
			URL:    "/anyway/:company/:from",
			Fields: []Field{{Name: "Company", Field: "company"}, fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("Who the fuck are you anyway, %s, why are you stirring up so much trouble, and, who pays you?", c.Param("company")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Asshole",
			URL:    "/asshole/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Fuck you, asshole.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Awesome",
			URL:    "/awesome/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "This is Fucking Awesome.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Back the fuck off",
			URL:    "/back/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("%s, back the fuck off.", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Bag",
			URL:    "/bag/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Eat a bag of fucking dicks.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Ballmer",
			URL:    "/ballmer/:name/:company/:from",
			Fields: []Field{nameField(), {Name: "Company", Field: "company"}, fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("Fucking %s is a fucking pussy. I'm going to fucking bury that guy, I have done it before, and I will do it again. I'm going to fucking kill %s.", c.Param("name"), c.Param("company")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Bday",
			URL:    "/bday/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("Happy Fucking Birthday, %s.", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Because",
			URL:    "/because/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Why? Because fuck you, that's why.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Blackadder",
			URL:    "/blackadder/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("%s, your head is as empty as a eunuch’s underpants. Fuck off!", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Bravo Mike",
			URL:    "/bm/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("Bravo mike, %s.", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Bucket",
			URL:    "/bucket/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Please choke on a bucket of cocks.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Bus",
			URL:    "/bus/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("Christ on a bendy-bus, %s, don't be such a fucking faff-arse.", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Bye",
			URL:    "/bye/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Fuckity bye-bye!", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Can I Use",
			URL:    "/caniuse/:tool/:from",
			Fields: []Field{{Name: "Tool", Field: "tool"}, fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("Can you use %s? Fuck no!", c.Param("tool")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Chainsaw",
			URL:    "/chainsaw/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("Fuck me gently with a chainsaw, %s. Do I look like Mother Teresa?", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Cocksplat",
			URL:    "/cocksplat/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("Fuck off %s, you worthless cocksplat", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Cool Story",
			URL:    "/cool/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Cool story, bro.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Cornbread",
			URL:    "/cornbread/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("What in the cornbread fuck, %s?", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Cup",
			URL:    "/cup/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "How about a nice cup of shut the fuck up?", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Dalton",
			URL:    "/dalton/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("%s: A fucking problem solving super-hero.", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Dense",
			URL:    "/dense/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "You disingenuous dense motherfucker!", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Deployment",
			URL:    "/deployment/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "This deployment can go and fuck off.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "{name} you are being the usual slimy hypocritical asshole... You may have had value ten years ago, but people will see that you don't anymore.",
			URL:    "/deraadt/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("%s you are being the usual slimy hypocritical asshole... You may have had value ten years ago, but people will see that you don't anymore.", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Diabetes",
			URL:    "/diabetes/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "I'd love to stop and chat to you but I'd rather have type 2 diabetes.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Donut",
			URL:    "/donut/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("%s, go and take a flying fuck at a rolling donut.", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Do Something",
			URL:    "/dosomething/:do/:something/:from",
			Fields: []Field{{Name: "Do", Field: "do"}, {Name: "Something", Field: "something"}, fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("%s the fucking %s!", c.Param("do"), c.Param("something")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Dumbledore",
			URL:    "/dumbledore/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Happiness can be found, even in the darkest of times, if one only remembers to fuck off.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Equity",
			URL:    "/equity/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("Equity only? Long hours? Zero Pay? Well %s, just sign me right the fuck up.", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Even",
			URL:    "/even/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "I can't fuckin' even.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Everyone",
			URL:    "/everyone/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Everyone can go and fuck off.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Everything",
			URL:    "/everything/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Fuck everything.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Family",
			URL:    "/family/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Fuck you, your whole family, your pets, and your feces.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Fascinating",
			URL:    "/fascinating/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Fascinating story, in what chapter do you shut the fuck up?", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Disappoint Fewer People",
			URL:    "/fewer/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("Go fuck yourself %s, you'll disappoint fewer people.", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Field of Fucks",
			URL:    "/field/:name/:from/:reference",
			Fields: []Field{nameField(), fromField(), {Name: "Reference", Field: "reference"}},
			Generate: func(c *gin.Context, _ string) (string, string) {
				name := c.Param("name")
				from := c.Param("from")
				msg := fmt.Sprintf("And %s said unto %s, 'Verily, cast thine eyes upon the field in which I grow my fucks', and %s gave witness unto the field, and saw that it was barren.", name, from, from)
				return msg, "- " + c.Param("reference")
			},
		},
		&Operation{
			Name:   "Flying",
			URL:    "/flying/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "I don't give a flying fuck.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Fuck That, Fuck You",
			URL:    "/ftfy/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Fuck That, Fuck You", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Fuck That Shit",
			URL:    "/fts/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("Fuck that shit, %s.", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "FYYFF",
			URL:    "/fyyff/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Fuck you, you fucking fuck.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Golf Foxtrot Yankee",
			URL:    "/gfy/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("Golf foxtrot yankee, %s.", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Give",
			URL:    "/give/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "I give zero fucks.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Greed",
			URL:    "/greed/:noun/:from",
			Fields: []Field{{Name: "Noun", Field: "noun"}, fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				noun := c.Param("noun")
				nounLower := strings.ToLower(noun)
				msg := fmt.Sprintf("The point is, ladies and gentleman, that %s -- for lack of a better word -- is good. %s is right. %s works. %s clarifies, cuts through, and captures the essence of the evolutionary spirit. %s, in all of its forms -- %s for life, for money, for love, knowledge -- has marked the upward surge of mankind.",
					nounLower, noun, noun, noun, noun, noun)
				return msg, subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Holygrail",
			URL:    "/holygrail/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "I don't want to talk to you, no more, you empty-headed animal, food trough wiper. I fart in your general direction. Your mother was a hamster and your father smelt of elderberries. Now go away or I shall taunt you a second time.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Fuck you and the horse you rode in on",
			URL:    "/horse/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Fuck you and the horse you rode in on.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Idea",
			URL:    "/idea/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "That sounds like a fucking great idea!", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Immensity",
			URL:    "/immensity/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "You can not imagine the immensity of the FUCK I do not give.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Fucking",
			URL:    "/ing/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("Fucking fuck off, %s.", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Jingle Bells",
			URL:    "/jinglebells/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Fuck you, fuck me, fuck your family. Fuck your father, fuck your mother, fuck you and me.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Keep",
			URL:    "/keep/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("%s: Fuck off. And when you get there, fuck off from there too. Then fuck off some more. Keep fucking off until you get back here. Then fuck off again.", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Keep Calm",
			URL:    "/keepcalm/:reaction/:from",
			Fields: []Field{{Name: "Reaction", Field: "reaction"}, fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("Keep the fuck calm and %s!", c.Param("reaction")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "King",
			URL:    "/king/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("Oh fuck off, just really fuck off you total dickface. Christ, %s, you are fucking thick.", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Legend",
			URL:    "/legend/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("%s, you're a fucking legend.", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Life",
			URL:    "/life/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Fuck my life.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Linus",
			URL:    "/linus/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("%s, there aren't enough swear-words in the English language, so now I'll have to call you perkeleen vittupää just to express my disgust and frustration with this crap.", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Check your fucking logs!",
			URL:    "/logs/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Check your fucking logs!", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Look",
			URL:    "/look/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("%s, do I look like I give a fuck?", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Looking",
			URL:    "/looking/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Looking for a fuck to give.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "LowPoly",
			URL:    "/lowpoly/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "You low polygon motherfucker!", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Madison",
			URL:    "/madison/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				name := c.Param("name")
				return fmt.Sprintf("What you've just said is one of the most insanely idiotic things I have ever heard, %s. At no point in your rambling, incoherent response were you even close to anything that could be considered a rational thought. Everyone in this room is now dumber for having listened to it. I award you no points %s, and may God have mercy on your soul.", name, name), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Maybe",
			URL:    "/maybe/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Maybe. Maybe not. Maybe fuck yourself.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Fuck Me",
			URL:    "/me/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Fuck me.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "mornin",
			URL:    "/mornin/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Happy fuckin' mornin'!", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "No",
			URL:    "/no/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "No fucks given.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Nugget",
			URL:    "/nugget/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("Well %s, aren't you a shining example of a rancid fuck-nugget.", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Fuck Off",
			URL:    "/off/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("Fuck off, %s.", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Fuck Off With",
			URL:    "/off-with/:behavior/:from",
			Fields: []Field{{Name: "Behavior", Field: "behavior"}, fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("Fuck off with %s", c.Param("behavior")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Outside",
			URL:    "/outside/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("%s, why don't you go outside and play hide-and-go-fuck-yourself?", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "This Thing In Particular",
			URL:    "/particular/:thing/:from",
			Fields: []Field{{Name: "Thing", Field: "thing"}, fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("Fuck this %s in particular.", c.Param("thing")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Pink",
			URL:    "/pink/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Well, fuck me pink.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Problem",
			URL:    "/problem/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("What the fuck is your problem %s?", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Programmer",
			URL:    "/programmer/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Fuck you, I'm a programmer, bitch!", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Pulp",
			URL:    "/pulp/:language/:from",
			Fields: []Field{{Name: "Language", Field: "language"}, fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("%s, motherfucker, do you speak it?", c.Param("language")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Question",
			URL:    "/question/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "To fuck off, or to fuck off (that is not a question)", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Rat's Arse",
			URL:    "/ratsarse/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "I don't give a rat's arse.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Retard",
			URL:    "/retard/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "You Fucktard!", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "That's fucking ridiculous",
			URL:    "/ridiculous/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "That's fucking ridiculous", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Rockstar",
			URL:    "/rockstar/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("%s, you're a fucking Rock Star!", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "RTFM",
			URL:    "/rtfm/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Read the fucking manual!", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "sake",
			URL:    "/sake/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "For Fuck's sake!", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Shakespeare",
			URL:    "/shakespeare/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("%s, Thou clay-brained guts, thou knotty-pated fool, thou whoreson obscene greasy tallow-catch!", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Fuck This Shit",
			URL:    "/shit/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Fuck this shit!", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Shut Up",
			URL:    "/shutup/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("%s, shut the fuck up.", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Single",
			URL:    "/single/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Not a single fuck was given.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Thanks",
			URL:    "/thanks/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Fuck you very much.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Fuck That",
			URL:    "/that/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Fuck that.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "You Think",
			URL:    "/think/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("%s, you think I give a fuck?", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Thinking",
			URL:    "/thinking/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("%s, what the fuck were you actually thinking?", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Fuck This",
			URL:    "/this/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Fuck this.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "This Guy",
			URL:    "/thumbs/:name/:from",
			Fields: []Field{fromField(), nameField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("Who has two thumbs and doesn't give a fuck? %s.", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Too",
			URL:    "/too/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Thanks, fuck you too.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Tucker",
			URL:    "/tucker/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Come the fuck in or fuck the fuck off.", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "understand",
			URL:    "/understand/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("Listen here %s!  What part of 'Fuck Off' don't you understand?", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Version",
			URL:    "/version",
			Fields: []Field{},
			Generate: func(_ *gin.Context, version string) (string, string) {
				return fmt.Sprintf("Version %s", version), "FOAAS"
			},
		},
		&Operation{
			Name:   "Waste",
			URL:    "/waste/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("I don't waste my fucking time with your bullshit %s!", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "What",
			URL:    "/what/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "What the fuck‽", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Xmas",
			URL:    "/xmas/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("Merry Fucking Christmas, %s.", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Yeah",
			URL:    "/yeah/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Fuck YEAH!", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Yoda",
			URL:    "/yoda/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("Fuck off, you must, %s.", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Fuck You",
			URL:    "/you/:name/:from",
			Fields: []Field{nameField(), fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return fmt.Sprintf("Fuck you, %s.", c.Param("name")), subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Zayn",
			URL:    "/zayn/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Ask me if I give a motherfuck ?!!", subtitleFrom(c)
			},
		},
		&Operation{
			Name:   "Zero",
			URL:    "/zero/:from",
			Fields: []Field{fromField()},
			Generate: func(c *gin.Context, _ string) (string, string) {
				return "Zero, that's the number of fucks I give.", subtitleFrom(c)
			},
		},
	)

	return ops
}
