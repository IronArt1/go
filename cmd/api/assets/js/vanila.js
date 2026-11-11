const backdrop = document.getElementById("backdrop")
const addMovieModal = document.getElementById("add-modal")
const addMovieButton = document.querySelector("header button")
const okButtonAddMovieModal = addMovieModal.querySelector(".btn--success")
const cancelButtonAddMovieModal = addMovieModal.querySelector(".btn--passive")
const userInputs = addMovieModal.querySelectorAll("input")
const mainSection = document.querySelector("main section")
const deleteModal = document.getElementById("delete-modal")
const listOfMovies = document.getElementById("movie-list")


const movies = []

const addMovieButtonClick = () => {
    toggleBackdrop();
    addMovieModal.classList.add("visible")    
}

const cancelButtonAddMovieModalClick = () => {
    toggleBackdrop();
    addMovieModal.classList.remove("visible")    
}

const okButtonAddMovieModalClick = () => {
    const movieTitle = userInputs[0].value; 
    const movieURL = userInputs[1].value; 
    const movieRating = userInputs[2].value;
    
    if (
        movieTitle.trim() === "" 
        || movieURL.trim() === "" 
        || movieRating.trim() === "" 
        || movieRating < 0 
        || movieRating > 5
    ) {
        alert("blqiudbqliudbqdi!")
        return;
    }

    const movie = {
        id: Math.random().toString(),
        title: movieTitle,
        url: movieURL,
        rating: movieRating,
    }

    movies.push(movie)

    closeAddMovieModal()
    renderNewMovie(        
        movie.id,
        movie.title,
        movie.url,
        movie.rating,
    )
    cleanUpUserInput()
    updateUI()

}

const closeAddMovieModal = () => {
    toggleBackdrop()
    addMovieModal.classList.remove("visible")
}

const clickBackdrop = () => {
    toggleBackdrop()
    if (addMovieModal.classList.contains("visiblle")) {
       addMovieModal.classList.remove("visiblle")     
    } else {
        deleteModal.classList.contains("visiblle")
    }
}

const renderNewMovie = (id,title,url,rating) => {
    const movieItem = document.createElement("li")
    movieItem.className = "movie-element"
    movieItem.innerHTML = `
        <div class="movie-element__image">
            <img src="${url}" alt="${title}" />
        </div>
        <div class="movie-element__info">
            <h2>${title}</span>
            <p>${rating} of 5</span>
        </div>
    `;

    movieItem.addEventListener(
        "click", 
        startDeleteMoveHandler.bind(null, id)
    )
    listOfMovies.append(movieItem) 
}

const startDeleteMoveHandler = (movieId) => {
    deleteModal.classList.add("visible")
    toggleBackdrop()

    yesButton = deleteModal.querySelector(".btn--danger")
    noButton = deleteModal.querySelector(".btn--passive")
    yesButton.replaceWith(yesButton.cloneNode(true))
    yesButton = deleteModal.querySelector(".btn--danger")
    yesButton.addEventListener("click", deleteMovieHandler.bind(null, movieId))
    noButton.removeEventListener("click", hideDeleteMovieModalHandler)
    noButton.addEventListener("click", hideDeleteMovieModalHandler)
}

const deleteMovieHandler = (movieId) => {
    index = 0

    console.log(movies)
    for (movie of movies) {
        if (movieId === movie.id) {
            break
        }

        index++
    }

    hideDeleteMovieModalHandler()
    movies.splice(index, 1)
    listOfMovies.children[index].remove()
}

const hideDeleteMovieModalHandler = () => {
    deleteModal.classList.remove("visible")
    toggleBackdrop()
}

const cleanUpUserInput = () => {
    for (const input of userInputs) {
        input.value = ""
    }
}

const updateUI = () => {
    if (movies.length > 0) {
        mainSection.style.display = "none"
    } else {
        mainSection.style.display = "block"
    }
}

const toggleBackdrop = () => {
    backdrop.classList.toggle("visible")
}



addMovieButton.addEventListener("click", addMovieButtonClick)
cancelButtonAddMovieModal.addEventListener("click", cancelButtonAddMovieModalClick)
okButtonAddMovieModal.addEventListener("click", okButtonAddMovieModalClick)