
#create a folder of images and download images of movies
mkdir -p public/images
image_url="https://image.tmdb.org/t/p/w500/1E5baAaEse26fej7uHcjOgEE2t2.jpg"

curl -fsSL -o public/images/sample-movie-poster.jpg "$image_url"

