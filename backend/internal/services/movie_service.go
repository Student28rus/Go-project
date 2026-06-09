package services

import (
	"errors"
	"movie-search-app/backend/internal/models"
	"strings"
)

type MovieService struct {
	details map[string]models.MovieDetails
}

var movieList = []models.Movie{
	{Title: "The Matrix", Year: "1999", ImdbID: "tt0133093", Type: "movie", Poster: "https://m.media-amazon.com/images/M/MV5BN2NmN2VhMTQtMDNiOS00NDlhLTliMjgtODE2ZTY0ODQyNDRhXkEyXkFqcGc@._V1_QL75_UX380_CR0,4,380,562_.jpg"},
	{Title: "The Matrix Reloaded", Year: "2003", ImdbID: "tt0234215", Type: "movie", Poster: "https://m.media-amazon.com/images/M/MV5BNjAxYjkxNjktYTU0YS00NjFhLWIyMDEtMzEzMTJjMzRkMzQ1XkEyXkFqcGc@._V1_SX300.jpg"},
	{Title: "The Matrix Revolutions", Year: "2003", ImdbID: "tt0242653", Type: "movie", Poster: "https://m.media-amazon.com/images/M/MV5BMjAxYjkxZTk0N2YtMTI1NS00NDU1LWEyODAtY2Q2ZTk0N2U1YjdkXkEyXkFqcGc@._V1_SX300.jpg"},
	{Title: "One", Year: "2020", ImdbID: "tt1234567", Type: "movie", Poster: "https://picsum.photos/seed/movie-one/300/450"},
}

var movieDetails = map[string]models.MovieDetails{
	"tt0133093": {
		Title:    "The Matrix",
		Year:     "1999",
		Rated:    "R",
		Released: "31 Mar 1999",
		Runtime:  "136 min",
		Genre:    "Action, Sci-Fi",
		Director: "Lana Wachowski, Lilly Wachowski",
		Writer:   "Lilly Wachowski, Lana Wachowski",
		Actors:   "Keanu Reeves, Laurence Fishburne, Carrie-Anne Moss",
		Plot:     "A computer hacker learns about the true nature of his reality and his role in the war against its controllers.",
		Poster:   "https://m.media-amazon.com/images/M/MV5BN2NmN2VhMTQtMDNiOS00NDlhLTliMjgtODE2ZTY0ODQyNDRhXkEyXkFqcGc@._V1_QL75_UX380_CR0,4,380,562_.jpg",
		Response: "True",
	},
	"tt0234215": {
		Title:    "The Matrix Reloaded",
		Year:     "2003",
		Rated:    "R",
		Released: "15 May 2003",
		Runtime:  "138 min",
		Genre:    "Action, Sci-Fi",
		Director: "Lana Wachowski, Lilly Wachowski",
		Writer:   "Lilly Wachowski, Lana Wachowski",
		Actors:   "Keanu Reeves, Laurence Fishburne, Carrie-Anne Moss",
		Plot:     "Neo and the rebel leaders estimate that they have 72 hours until 250,000 probes discover Zion and destroy it.",
		Poster:   "https://m.media-amazon.com/images/M/MV5BNjAxYjkxNjktYTU0YS00NjFhLWIyMDEtMzEzMTJjMzRkMzQ1XkEyXkFqcGc@._V1_SX300.jpg",
		Response: "True",
	},
	"tt0242653": {
		Title:    "The Matrix Revolutions",
		Year:     "2003",
		Rated:    "R",
		Released: "05 Nov 2003",
		Runtime:  "129 min",
		Genre:    "Action, Sci-Fi",
		Director: "Lana Wachowski, Lilly Wachowski",
		Writer:   "Lilly Wachowski, Lana Wachowski",
		Actors:   "Keanu Reeves, Laurence Fishburne, Carrie-Anne Moss",
		Plot:     "The human city of Zion defends itself against the massive invasion of the machines.",
		Poster:   "https://m.media-amazon.com/images/M/MV5BMjAxYjkxZTk0N2YtMTI1NS00NDU1LWEyODAtY2Q2ZTk0N2U1YjdkXkEyXkFqcGc@._V1_SX300.jpg",
		Response: "True",
	},
	"tt1234567": {
		Title:    "One",
		Year:     "2020",
		Rated:    "PG-13",
		Released: "01 Jan 2020",
		Runtime:  "105 min",
		Genre:    "Drama",
		Director: "Ivan Petrov",
		Writer:   "Sergey Ivanov",
		Actors:   "Ivan Ivanov, Anna Petrova",
		Plot:     "История одного человека, пытающегося изменить свою судьбу.",
		Poster:   "https://picsum.photos/seed/movie-one/300/450",
		Response: "True",
	},
}

func NewMovieService() *MovieService {
	return &MovieService{details: movieDetails}
}

func (s *MovieService) Search(query string) ([]models.Movie, error) {
	if query == "" {
		return nil, errors.New("query is required")
	}
	query = strings.ToLower(query)
	result := make([]models.Movie, 0)
	for _, movie := range movieList {
		if strings.Contains(strings.ToLower(movie.Title), query) || strings.Contains(strings.ToLower(movie.Year), query) {
			result = append(result, movie)
		}
	}
	return result, nil
}

func (s *MovieService) GetByID(id string) (models.MovieDetails, error) {
	if id == "" {
		return models.MovieDetails{}, errors.New("id is required")
	}
	if details, ok := s.details[id]; ok {
		return details, nil
	}
	return models.MovieDetails{}, errors.New("movie not found")
}
