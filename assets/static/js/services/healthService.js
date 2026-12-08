async function getGoogleHealthConnection(){

    return apiGet(
        "/health/google/connection"
    )

}


async function startGoogleHealthConnection(){

    return apiRequest(
        "/health/google/connect",
        {
            method: "GET",
            headers: {
                "Accept": "application/json"
            }
        }
    )

}


async function getActivityHistory(from, to){

    const query =
    new URLSearchParams({
        from,
        to
    })

    return apiGet(
        `/health/google/get-activity-history?${query}`
    )

}


async function getVitalsHistory(from, to){

    const query =
    new URLSearchParams({
        from,
        to
    })

    return apiGet(
        `/health/google/get-vitals-history?${query}`
    )

}


async function getDailySleep(date){

    const query =
    new URLSearchParams({
        date
    })

    return apiGet(
        `/health/google/get-daily-sleep?${query}`
    )

}


async function syncDailyActivity(){

    return apiPost(
        "/health/google/sync-daily-activity"
    )

}


async function syncDailyVitals(){

    return apiPost(
        "/health/google/sync-daily-vitals"
    )

}


async function syncSleep(){

    return apiPost(
        "/health/google/sync-sleep"
    )

}
