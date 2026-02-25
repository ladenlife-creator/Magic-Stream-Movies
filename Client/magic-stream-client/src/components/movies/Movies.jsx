import Movie from '../movie/Movie';

const Movies = ({ movies, updateMovieReview, message }) => {
  const hasMovies = movies && movies.length > 0;
  const heroMovie = hasMovies ? movies[0] : null;

  return (
    <div className="ms-page">
      {hasMovies && heroMovie && (
        <section className="ms-hero">
          <div
            className="ms-hero-backdrop"
            style={{
              backgroundImage: `url(${heroMovie.backdrop_path || heroMovie.poster_path})`,
            }}
          />
          <div className="ms-hero-content">
            <h1 className="ms-hero-title">{heroMovie.title}</h1>
            <div className="ms-hero-meta">
              {heroMovie.imdb_id && <span>IMDb: {heroMovie.imdb_id}</span>}
            </div>
            <div className="ms-hero-actions">
              <button
                type="button"
                className="ms-hero-button-primary"
                onClick={() => {
                  if (heroMovie.youtube_id) {
                    window.location.href = `/stream/${heroMovie.youtube_id}`;
                  }
                }}
              >
                ▶ Play
              </button>
              {updateMovieReview && (
                <button
                  type="button"
                  className="ms-hero-button-secondary"
                  onClick={() => updateMovieReview(heroMovie.imdb_id)}
                >
                  ℹ More Info
                </button>
              )}
            </div>
            {heroMovie.ranking?.ranking_name && (
              <div className="ms-hero-ranking-badge">
                {heroMovie.ranking.ranking_name}
              </div>
            )}
          </div>
        </section>
      )}

      <section className="ms-section">
        <h2 className="ms-row-title">All Movies</h2>
        <p className="ms-row-subtitle">Browse our catalog just like on Netflix.</p>

        {hasMovies ? (
          <div className="ms-row-scroller">
            {movies.map((movie) => (
              <Movie
                key={movie._id}
                updateMovieReview={updateMovieReview}
                movie={movie}
              />
            ))}
          </div>
        ) : (
          <h2 className="ms-empty-message">{message}</h2>
        )}
      </section>
    </div>
  );
};

export default Movies;
