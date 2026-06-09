import { getJson } from "./api";

export const searchMovies = (query) =>
  getJson(`/api/movies?query=${encodeURIComponent(query)}`);
export const fetchMovieDetails = (id) =>
  getJson(`/api/movies/${encodeURIComponent(id)}`);
