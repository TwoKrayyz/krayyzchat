const LAUNCHPAD = document.getElementById("launchpad");

const API_VERSION = "v1";

async function checkStatus() {
    const response = await fetch(`/api/${API_VERSION}/auth/status`);
    const data = await response.json();
    console.log(data);

    if (data.authorized === false) {
        LAUNCHPAD.innerHTML = "Sign up";
    }

    if (data.authorized === true) {
        LAUNCHPAD.innerHTML = "Open";
    }
}
checkStatus();

function checkLaunchpad() {
    if (LAUNCHPAD.innerHTML === "Sign up") window.location.href = "/signup";
    if (LAUNCHPAD.innerHTML === "Open") window.location.href = "/me";
}

LAUNCHPAD.addEventListener("click", checkLaunchpad)