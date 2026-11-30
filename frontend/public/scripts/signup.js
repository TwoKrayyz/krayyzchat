const signupForm = document.getElementById("signupForm");

async function signupHandler(event) {
    event.preventDefault();

    const signupData = new FormData(signupForm);
    const username = signupData.get("username");
    const password = signupData.get("password");

    const signupPayload = {
        method: "POST",
        headers: {
            "Content-Type": "application/json"
        },
        body: JSON.stringify({
            username: username,
            password: password
        })
    };

    fetch("/signup", signupPayload)
        .then(response => response.json())
        .then(data => console.log(data))
        .catch(err => console.error(err));
}

signupForm.addEventListener("submit", signupHandler);