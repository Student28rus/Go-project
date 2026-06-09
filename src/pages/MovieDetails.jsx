import { useEffect, useState } from "react";
import { useParams, Link } from "react-router-dom";
import { fetchMovieDetails } from "../api/moviesApi";

export default function MovieDetails() {
  const { id } = useParams();
  const [movie, setMovie] = useState(null);
  const [status, setStatus] = useState("loading");
  const [message, setMessage] = useState("");

  useEffect(() => {
    const load = async () => {
      if (!id) {
        setStatus("error");
        setMessage("Ошибка! Фильм не найден");
        return;
      }
      try {
        const data = await fetchMovieDetails(id);
        // backend returns movie details object or error
        if (data && Object.keys(data).length > 0) {
          setMovie(data);
          setStatus("success");
        } else {
          setStatus("error");
          setMessage("Фильм не найден");
        }
      } catch {
        setStatus("error");
        setMessage("Ошибка запроса!");
      }
    };
    load();
  }, [id]);

  return (
    <main>
      <div className="container">
        <div className="js-details_container details_container">
          <Link to="/" className="details__link">
            <div className="details__container-img">
              <h2 className="details__container-title">Назад к поиску</h2>
            </div>
          </Link>
          {status === "loading" && <p>Загрузка...</p>}
          {status === "error" && <p>{message}</p>}
          {status === "success" && movie && (
            <>
              <div className="details__container">
                <div className="details">
                  <img
                    className="details__image"
                    src={movie.Poster}
                    alt={movie.Title}
                  />
                </div>
                <div className="details">
                  <h1 className="details__title">{movie.Title}</h1>
                  <p className="details__info">
                    Year:<span className="details__value">{movie.Year}</span>
                  </p>
                  <p className="details__info">
                    Rated: <span className="details__value">{movie.Rated}</span>
                  </p>
                  <p className="details__info">
                    Released:{" "}
                    <span className="details__value">{movie.Released}</span>
                  </p>
                  <p className="details__info">
                    Runtime:{" "}
                    <span className="details__value">{movie.Runtime}</span>
                  </p>
                  <p className="details__info">
                    Genre: <span className="details__value">{movie.Genre}</span>
                  </p>
                  <p className="details__info">
                    Director:{" "}
                    <span className="details__value">{movie.Director}</span>
                  </p>
                  <p className="details__info">
                    Writer:{" "}
                    <span className="details__value">{movie.Writer}</span>
                  </p>
                  <p className="details__info">
                    Actors:{" "}
                    <span className="details__value">{movie.Actors}</span>
                  </p>
                </div>
              </div>
              <div className="about__container">
                <p className="about__paragraph">{movie.Plot}</p>
              </div>
            </>
          )}
        </div>
      </div>
    </main>
  );
}
