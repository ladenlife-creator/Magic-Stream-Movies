import Button from 'react-bootstrap/Button';
import { Link } from 'react-router-dom';
import { FontAwesomeIcon } from '@fortawesome/react-fontawesome';
import { faCirclePlay } from '@fortawesome/free-solid-svg-icons';
import './Movie.css';

const Movie = ({ movie, updateMovieReview }) => {
  return (
    <div className="ms-movie">
      <Link
        to={`/stream/${movie.youtube_id}`}
        style={{ textDecoration: 'none', color: 'inherit' }}
      >
        <div className="ms-movie-card movie-card">
          <img
            src={movie.poster_path}
            alt={movie.title}
            className="ms-movie-poster"
          />

          <div className="ms-movie-overlay">
            <div className="ms-movie-play-icon">
              <FontAwesomeIcon icon={faCirclePlay} />
            </div>

            <div className="ms-movie-meta">
              <h4 className="ms-movie-title">{movie.title}</h4>
              {movie.imdb_id && (
                <p className="ms-movie-imdb">IMDb: {movie.imdb_id}</p>
              )}

              <div className="ms-movie-meta-bottom">
                {movie.ranking?.ranking_name && (
                  <span className="ms-movie-ranking">
                    {movie.ranking.ranking_name}
                  </span>
                )}

                {updateMovieReview && (
                  <Button
                    size="sm"
                    variant="outline-light"
                    onClick={(e) => {
                      e.preventDefault();
                      updateMovieReview(movie.imdb_id);
                    }}
                  >
                    Review
                  </Button>
                )}
              </div>
            </div>
          </div>
        </div>
      </Link>
    </div>
  );
};

export default Movie;
