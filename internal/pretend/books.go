package pretend

// What the pretend library already has, or is already getting.
var library = map[string]string{
	"b1 audiobook": "available",
	"b1 ebook":     "available",
	"b2 audiobook": "available",
	"b3 audiobook": "downloading",
}

// Made up, apart from two old classics that have real covers.
var books = append([]book{
	made("b1", "The Lantern Office", "Idris Vane", "Mara Holt", "Lantern Office", "1", 2021),
	made("b2", "Ink and Alibi", "Idris Vane", "Mara Holt", "Lantern Office", "2", 2022),
	made("b3", "The Clerk Who Wasn't", "Idris Vane", "Mara Holt", "Lantern Office", "3", 2024),
	made("b4", "Nine Quiet Rooms", "Idris Vane", "Mara Holt", "Lantern Office", "4", 2026),
	made("b5", "A Field Guide to Borrowed Weather and Other Small Disasters of the Northern Coast", "Philippa Oyelaran-Castellanos", "", "", "", 2019),
	made("b6", "Salt Year", "Tomas Brandt", "Ines Coll", "", "", 2023),
}, classic("b7", "The Moonstone", "Wilkie Collins", 1868, "8237041"), classic("b8", "The Time Machine", "H. G. Wells", 1895, "9009316"))

func made(id, title, author, narrator, series, number string, year int) book {
	b := book{ID: id, Title: title, Authors: []string{author}, Narrators: []string{}, Year: year}
	if narrator != "" {
		b.Narrators = append(b.Narrators, narrator)
	}
	if series != "" {
		b.Series, b.SeriesNo = &series, &number
	}
	return b
}

func classic(id, title, author string, year int, cover string) book {
	b := made(id, title, author, "", "", "", year)
	b.Cover = new("https://covers.openlibrary.org/b/id/" + cover + "-M.jpg")
	return b
}
