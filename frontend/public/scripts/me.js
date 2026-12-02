async function getUser() {
    const response = await fetch("/api/v1/me");

    const user = await response.json();

    document.getElementById("username").textContent = user.username;
}

getUser();