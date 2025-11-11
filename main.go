package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strings"
	"time"
)

var templates = template.Must(template.ParseGlob("templates/*.html"))

// Post represents a single blog entry.
type Post struct {
	Slug            string
	Title           string
	Author          string
	Date            string
	Body            template.HTML
	MusicPlayer     template.HTML
	ProfileImageURL string
	BackgroundColor string
	AboutMe         template.HTML

	// MySpace Customization Feature:
	CustomCSS template.CSS
}

// A simple in-memory slice to store our posts for now
var posts = []Post{
	{
		Slug:            "the-beginning",
		Title:           "OMG, My Blog Is Live!!!",
		Author:          "brokenpieceslive",
		Date:            "October 20, 2025",
		Body:            template.HTML("<p>Hey everyone! Welcome to my official online journal. I'll be posting about my life, my cats, and how much I hate homework.</p><p>P.S. Make sure you comment below and check out my sweet new profile layout!</p>"),
		BackgroundColor: "#800080",
		ProfileImageURL: "/static/images/profile.jpg",
		AboutMe: template.HTML(`
            <p><strong>Status:</strong> Busy writing lyrics and avoiding my responsibilities.</p>
            <p><strong>Interests:</strong> Emo music, black eyeliner, my Top 8 friends, and deep thoughts xD</p>
            <p style="color:red; font-style:italic;">Don't forget to sign my guestbook!</p>
        `),
		CustomCSS: template.CSS(`
            .post-body { 
                background-color: #00FFFF; /* Aqua */
                color: #FF00FF; /* Fuchsia text */
                border: 4px groove red;
                padding: 15px;
                font-family: 'Times New Roman', serif;
            }
            a:hover { 
                text-decoration: underline wavy yellow;
            }
        `),

		MusicPlayer: template.HTML(`
            <iframe 
                width="560" 
				height="315" 
				src="https://www.youtube.com/embed/uE-1RPDqJAY?si=WPQ19fLrVnAeuww-&autoplay=1&mute=1" title="YouTube video player" frameborder="0" allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share" referrerpolicy="strict-origin-when-cross-origin" allowfullscreen>
            </iframe>
        `),
	},
}

// Friend represents a user in the friend list.
type Friend struct {
	Name string
	URL  string
}

// Global or function-scoped data store for the friends
var myFriends = []Friend{
	{Name: "Tom (The Original)", URL: "https://www.myspace.com/tom"},
	{Name: "brokenpieceslive", URL: "/profile/brokenpieceslive"},
	{Name: "evanescence", URL: "https://en.wikipedia.org/wiki/Evanescence"},
	{Name: "crazy4scape", URL: "https://oldschool.runescape.com/"},
	{Name: "gymgirl", URL: "https://play.cplegacy.com/"},
}

var guestbookEntries = []GuestbookEntry{
	{Author: "dumbdumb", Text: "woahhhh dude when did u join???", Date: "11/01/25"},
}

// Define a struct to hold the data we pass to the template
type PageData struct {
	Title   string
	Content template.HTML
	Post
	Posts     []Post
	Friends   []Friend
	Guestbook []GuestbookEntry
}

type GuestbookEntry struct {
	Author string
	Text   string
	Date   string
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Define a default Post to pull music/style data from for the homepage
	var defaultProfilePost Post
	if len(posts) > 0 {
		defaultProfilePost = posts[0]
	}

	// 2. Create the PageData with all required fields
	data := PageData{
		Title:   "My JessSpace Blog - Home",
		Content: template.HTML("<h2 style='color:magenta; border: 3px dashed black; padding: 10px;'>Welcome to My Profile!</h2><p style='font-family: Comic Sans MS; background-color: lime;'>Check out my blog posts below!</p>"),

		Post: defaultProfilePost,

		//Pass the entire, current global list of posts
		Posts: posts,

		Friends:   myFriends,
		Guestbook: guestbookEntries,
	}

	// 3. Execute the template
	err := templates.ExecuteTemplate(w, "home.html", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func postHandler(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimPrefix(r.URL.Path, "/blog-post/")
	var targetPost *Post

	for i := range posts {
		// Compare the slug from the element at index 'i'
		if posts[i].Slug == slug {
			// Point directly to the element within the global 'posts' slice
			targetPost = &posts[i]
			break
		}
	}

	if targetPost == nil {
		// If targetPost is still nil, the post was not found.
		http.NotFound(w, r)
		return
	}

	// 2. Create the combined data object
	data := PageData{
		Post:    *targetPost, // Embeds all fields from the found Post struct
		Friends: myFriends,
	}

	// 3. Pass the new combined data to the template
	err := templates.ExecuteTemplate(w, "post.html", data)
	if err != nil {
		http.Error(w, "Error rendering template: "+err.Error(), http.StatusInternalServerError)
	}
}

// Displays the form defined in add.html
func addPostHandler(w http.ResponseWriter, r *http.Request) {
	err := templates.ExecuteTemplate(w, "add.html", nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// Processes the submitted form data
func savePostHandler(w http.ResponseWriter, r *http.Request) {
	// Only allow POST requests
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// 1. Parse the form data
	r.ParseForm()

	// 2. Construct the new post
	newPost := Post{
		Slug:      strings.ToLower(strings.ReplaceAll(r.FormValue("title"), " ", "-")), // Basic slug generation
		Title:     r.FormValue("title"),
		Author:    r.FormValue("author"),
		Date:      time.Now().Format("Jan 2, 2006"), // Format current date
		Body:      template.HTML(r.FormValue("body")),
		CustomCSS: template.CSS(r.FormValue("customcss")),
		MusicPlayer: template.HTML(`
			<iframe width="560" height="315" 
    			src="https://www.youtube.com/embed/uE-1RPDqJAY?si=WPQ19fLrVnAeuww-&autoplay=1&mute=1" 
    			title="YouTube video player" frameborder="0" 
    			allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share; autoplay" 
    			referrerpolicy="strict-origin-when-cross-origin" allowfullscreen>
			</iframe>`),
		BackgroundColor: posts[0].BackgroundColor,
		ProfileImageURL: posts[0].ProfileImageURL,
		AboutMe:         posts[0].AboutMe,
	}

	// 3. Append the new post to the global slice
	posts = append([]Post{newPost}, posts...)

	// 4. Redirect to the newly created post
	http.Redirect(w, r, "/blog-post/"+newPost.Slug, http.StatusSeeOther)
}

func deletePostHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// 1. Extract the slug from the URL
	slugToDelete := strings.TrimPrefix(r.URL.Path, "/admin/delete-post/")

	// 2. Find and remove the post from the slice
	indexToRemove := -1
	for i, p := range posts {
		if p.Slug == slugToDelete {
			indexToRemove = i
			break
		}
	}

	if indexToRemove != -1 {
		posts = append(posts[:indexToRemove], posts[indexToRemove+1:]...)
	}

	// 3. Redirect back to the home page
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// Displays the profile editing form, pre-filled with current data.
func editProfileHandler(w http.ResponseWriter, r *http.Request) {
	if len(posts) == 0 {
		http.Error(w, "Cannot edit profile: No posts exist.", http.StatusInternalServerError)
		return
	}

	// Pass the profile post data (posts[0]) to the template
	data := PageData{
		Title: "Edit Profile",
		Post:  posts[0],
	}

	err := templates.ExecuteTemplate(w, "edit_profile.html", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// Processes the submitted form data and updates the global 'posts' slice.
func saveAboutMeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	//We only modify the first post (index 0) for profile data
	if len(posts) == 0 {
		http.Error(w, "Cannot save profile: No posts exist.", http.StatusInternalServerError)
		return
	}

	// 1. Parse the form data
	r.ParseForm()

	newAboutMe := r.FormValue("about_me")
	newBgColor := r.FormValue("bg_color")

	// 2. UPDATE THE GLOBAL SLICE (in-memory persistence)
	// We update the AboutMe field of the first post directly.
	posts[0].AboutMe = template.HTML(newAboutMe)
	posts[0].BackgroundColor = newBgColor

	// 3. Redirect back to the home page to see the update
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func saveGuestbookHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	r.ParseForm()

	// Get form values
	author := r.FormValue("guestbook_author")
	text := r.FormValue("guestbook_text")

	if author == "" || text == "" {
		http.Redirect(w, r, "/?error=empty", http.StatusSeeOther)
		return
	}

	// Create a new entry and prepend it to the global slice
	newEntry := GuestbookEntry{
		Author: author,
		Text:   text,
		Date:   time.Now().Format("01/02/06 15:04"),
	}

	guestbookEntries = append([]GuestbookEntry{newEntry}, guestbookEntries...)

	// Redirect back to the homepage
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func main() {
	// 1. Serve static files
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// 2. Define main routes
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/blog-post/", postHandler)
	http.HandleFunc("/admin/add-post", addPostHandler)
	http.HandleFunc("/admin/save-post", savePostHandler)
	http.HandleFunc("/admin/delete-post/", deletePostHandler)
	http.HandleFunc("/admin/edit-profile", editProfileHandler)
	http.HandleFunc("/admin/save-about-me", saveAboutMeHandler)
	http.HandleFunc("/guestbook/save", saveGuestbookHandler)

	// 3. Start the server
	fmt.Println("Server starting on :8080...")
	http.ListenAndServe(":8080", nil)
}
