const signinForm = document.getElementById("signinForm");

async function signinHandler(event) {
    event.preventDefault();

    const signinData = new FormData(signinForm);
    const username = signinData.get("username");
    const password = signinData.get("password");

    const signinPayload = {
        method: "POST",
        headers: {
            "Content-Type": "application/json"
        },
        body: JSON.stringify({
            username: username,
            password: password
        })
    };

    fetch("/signin", signinPayload)
        .then(response => response.json())
        .then(data => {
            console.log(data)

            if (data.redirect) {
                window.location.href = data.redirect;
                return;
            }
        })
        .catch(err => console.error(err));
}

signinForm.addEventListener("submit", signinHandler);