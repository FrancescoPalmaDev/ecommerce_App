package main

func main() {
	cfg := config{
		addr: ":8080",
		db:   dbConfig{},
	}

	api := application{
		config: cfg,
	}
}

//https://www.youtube.com/watch?v=s3XItrqfccw&t=4658s
