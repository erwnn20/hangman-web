const keyboardDiv = document.querySelector(".keyboard");
const lettersAlreadyGuessed = document.getElementById("keyboard").value;

keyboardDiv.addEventListener("click", (event) => {
    if (event.target.tagName === "BUTTON") {
        const letter = event.target.innerText;
        document.getElementById("letterInput").value = letter;
        keyboardDiv.submit();
    }
});

for (let i = 97; i <= 122; i++) {
    const button = document.createElement("button");
    const letter = String.fromCharCode(i);
    button.innerText = letter;

    if (lettersAlreadyGuessed.includes(letter)) {
        button.classList.add("disabled");
    }

    keyboardDiv.appendChild(button);
}