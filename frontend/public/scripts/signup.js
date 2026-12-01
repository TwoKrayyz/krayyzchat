const signupForm = document.getElementById("signupForm");

async function signupHandler(event) {
    event.preventDefault();

    const signupData = new FormData(signupForm);
    const displayName = signupData.get("displayName");
    const username = signupData.get("username");
    const email = signupData.get("email");
    const password = signupData.get("password");
    const dateOfBirth = signupData.get("dateOfBirth");

    const signupPayload = {
        method: "POST",
        headers: {
            "Content-Type": "application/json"
        },
        body: JSON.stringify({
            displayName: displayName,
            username: username,
            email: email,
            password: password,
            dateOfBirth: dateOfBirth
        })
    };

    fetch("/signup", signupPayload)
        .then(response => response.json())
        .then(data => console.log(data))
        .catch(err => console.error(err));
}

signupForm.addEventListener("submit", signupHandler);