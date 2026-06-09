import MovieCard from "./MovieCard";

export default function MovieList({ movies, onSelect }) {
  return (
    <ul className="js-movie__list movie__list">
      {movies.map((movie) => (
        <MovieCard key={movie.imdbID} movie={movie} onSelect={onSelect} />
      ))}
    </ul>
  );
}
