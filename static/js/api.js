function get(url, cb) {
    $.ajax({
        url: url,
        type: 'GET',
        dataType: 'json',
        success: cb
    });
}

function post(url, data, cb) {
    $.ajax({
        url: url,
        type: 'POST',
        contentType: 'application/json; charset=utf-8',
        dataType: 'json',
        data: JSON.stringify(data),
        success: cb
    });
}