import { createBrowserRouter, Navigate } from "react-router-dom";
import Home from "./pages/Home";
import MovieDetails from "./pages/MovieDetails";
import Projects from "./pages/Projects";
import Services from "./pages/Services";
import Contacts from "./pages/Contacts";

const router = createBrowserRouter(
  [
    { path: "/", element: <Home /> },
    { path: "/projects", element: <Projects /> },
    { path: "/projects/:id", element: <MovieDetails /> },
    { path: "/services", element: <Services /> },
    { path: "/contacts", element: <Contacts /> },
    { path: "*", element: <Navigate to="/" replace /> },
  ],
  {
    future: {
      v7_startTransition: true,
      v7_relativeSplatPath: true,
    },
  },
);

export default router;
