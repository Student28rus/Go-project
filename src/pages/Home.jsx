import { useEffect, useState } from "react";
import { useNavigate } from "react-router-dom";
import { searchMovies } from "../api/moviesApi";
import MovieList from "../components/MovieList";

const NOT_FOUND_MOVIE = "По вашему запросу не найденно результатов";

export default function Home() {
  const [movies, setMovies] = useState([]);
  const [query, setQuery] = useState("");
  const [status, setStatus] = useState("idle");
  const [message, setMessage] = useState("");
  const [searchActive, setSearchActive] = useState(false);
  const navigate = useNavigate();

  useEffect(() => {
    const stored = localStorage.getItem("movies");
    if (stored) {
      setMovies(JSON.parse(stored));
    }
  }, []);

  useEffect(() => {
    localStorage.setItem("movies", JSON.stringify(movies));
  }, [movies]);

  const handleSearch = async () => {
    const trimmed = query.trim();
    if (!trimmed) {
      alert("Введите название фильма");
      return;
    }
    setSearchActive(true);
    setStatus("loading");
    setMessage("");
    try {
      const data = await searchMovies(trimmed);
      // backend returns an array of movies
      if (Array.isArray(data) && data.length > 0) {
        setMovies(data);
        setStatus("success");
      } else {
        setStatus("error");
        setMessage(NOT_FOUND_MOVIE);
      }
    } catch {
      setStatus("error");
      setMessage("Ошибка запроса");
    }
  };

  const handleSelect = (id) => {
    navigate(`/projects/${id}`);
  };

  return (
    <main>
      <div className="container">
        <div className="app__container">
          <h1 className="app__header">Приложение 'Поиск фильмов'</h1>
          <div className="search__container">
            <input
              className="js-search__input search__input"
              type="text"
              name="name"
              value={query}
              placeholder="Название фильма"
              onChange={(event) => setQuery(event.target.value)}
            />
            <button
              className={
                searchActive
                  ? "js-search__button search__button search__button-active"
                  : "js-search__button search__button"
              }
              type="button"
              onClick={handleSearch}
            >
              Найти
            </button>
          </div>
          {status === "error" ? (
            <p>{message}</p>
          ) : (
            <MovieList movies={movies} onSelect={handleSelect} />
          )}
        </div>
      </div>
    </main>
  );
}
