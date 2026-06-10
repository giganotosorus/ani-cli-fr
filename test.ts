const res = await fetch("https://anime-sama.to/template-php/defaut/fetch.php", {
    "headers": {
        "User-Agent": "Mozilla/5.0 (X11; Linux x86_64; rv:151.0) Gecko/20100101 Firefox/151.0",
        "Content-Type": "application/x-www-form-urlencoded; charset=UTF-8",
        "X-Requested-With": "XMLHttpRequest",
    },
    "referrer": "https://anime-sama.to/",
    "body": "query=one",
    "method": "POST",
});

console.log(await res.text())


export {}