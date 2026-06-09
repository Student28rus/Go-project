export default function MovieCard({ movie, onSelect }) {
  return (
    <li
      className="movies__container"
      data-id={movie.imdbID}
      onClick={() => onSelect(movie.imdbID)}
    >
      <div className="card__image">
        <img className="card__img" src={movie.Poster} alt={movie.Title} />
      </div>
      <div className="card">
        <h3 className="card__header">{movie.Title}</h3>
        <p className="card__year">{movie.Year}</p>
        <p className="card__type">{movie.Type}</p>
      </div>
    </li>
  );
}
