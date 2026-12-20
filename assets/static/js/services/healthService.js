async function getGoogleHealthConnection(){

    return apiGet(
        "/health/google/connection"
    )

}

async function getHealthAutoSyncSettings(){

    return apiGet(
        "/health/google/auto-sync"
    )

}


async function setHealthAutoSyncEnabled(enabled){

    return apiPut(
        "/health/google/auto-sync",
        {
            enabled
        }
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


async function getDailyActivity(date){

    const query =
    new URLSearchParams({
        date
    })

    return apiGet(
        `/health/google/get-daily-activity?${query}`
    )

}


async function getActivityTrends(period){

    const query =
    new URLSearchParams({
        period
    })

    return apiGet(
        `/health/google/get-activity-trends?${query}`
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


async function getVitalsTrends(period){

    const query =
    new URLSearchParams({
        period
    })

    return apiGet(
        `/health/google/get-vitals-trends?${query}`
    )

}


async function getDailyVitals(date){

    const query =
    new URLSearchParams({
        date
    })

    return apiGet(
        `/health/google/get-daily-vitals?${query}`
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


async function getSleepHistory(from, to){

    const query =
    new URLSearchParams({
        from,
        to
    })

    return apiGet(
        `/health/google/get-sleep-history?${query}`
    )

}


async function getSleepTrends(period){

    const query =
    new URLSearchParams({
        period
    })

    return apiGet(
        `/health/google/get-sleep-trends?${query}`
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


const googleHealthReauthorizationStorageKey =
"health.google.reauthorization_required"


function isGoogleHealthReauthorizationRequired(connection){

    if(connection && connection.reauthorization_required){
        sessionStorage.setItem(
            googleHealthReauthorizationStorageKey,
            "true"
        )
    }

    return sessionStorage.getItem(
        googleHealthReauthorizationStorageKey
    ) === "true"

}


function markGoogleHealthReauthorizationRequired(){

    sessionStorage.setItem(
        googleHealthReauthorizationStorageKey,
        "true"
    )

    const pages = [
        {
            card: "healthConnectionCard",
            title: "healthConnectionTitle",
            description: "healthConnectionDescription",
            connect: "healthConnectButton",
            badge: "healthConnectedBadge",
            sync: "healthSyncButton"
        },
        {
            card: "healthActivityConnectionCard",
            title: "healthActivityConnectionTitle",
            description: "healthActivityConnectionDescription",
            connect: "healthActivityConnectButton",
            badge: "healthActivityConnectedBadge",
            sync: "healthActivitySyncButton"
        },
        {
            card: "healthSleepConnectionCard",
            title: "healthSleepConnectionTitle",
            description: "healthSleepConnectionDescription",
            connect: "healthSleepConnectButton",
            badge: "healthSleepConnectedBadge",
            sync: "healthSleepSyncButton"
        },
        {
            card: "healthVitalsConnectionCard",
            title: "healthVitalsConnectionTitle",
            description: "healthVitalsConnectionDescription",
            connect: "healthVitalsConnectButton",
            badge: "healthVitalsConnectedBadge",
            sync: "healthVitalsSyncButton"
        }
    ]

    pages.forEach(
        page => {
            const card =
            document.getElementById(page.card)

            if(!card){
                return
            }

            document.getElementById(page.title).textContent =
            "Google Health needs reconnection"

            document.getElementById(page.description).textContent =
            "Google no longer accepts the saved authorization. Reconnect to sync health data."

            const connectButton =
            document.getElementById(page.connect)
            connectButton.hidden = false
            connectButton.textContent = "Reconnect Google Health"

            document.getElementById(page.badge).hidden = true
            document.getElementById(page.sync).disabled = true
            card.classList.remove("is-connected")
        }
    )

    const autoSyncToggle =
    document.getElementById(
        "healthAutoSyncEnabled"
    )

    if(autoSyncToggle){
        autoSyncToggle.disabled = true
    }

}


function clearGoogleHealthReauthorizationRequired(){

    sessionStorage.removeItem(
        googleHealthReauthorizationStorageKey
    )

}
