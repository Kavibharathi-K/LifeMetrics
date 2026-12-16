function getUserTimeZone(){

    const timeZone =
    Intl.DateTimeFormat()
    .resolvedOptions()
    .timeZone

    if(!timeZone){
        throw new Error("Unable to determine your time zone")
    }

    return timeZone

}


function getUserLocalDate(){

    const parts =
    new Intl.DateTimeFormat(
        "en-US",
        {
            timeZone: getUserTimeZone(),
            year: "numeric",
            month: "2-digit",
            day: "2-digit"
        }
    ).formatToParts(new Date())

    const values = {}

    parts.forEach(part => {
        values[part.type] = part.value
    })

    return `${values.year}-${values.month}-${values.day}`

}


async function getMealsByDate(date){

    return apiGet(
        `/meals/getmealsbydate?date=${encodeURIComponent(date)}`
    )

}


async function addMealItem(payload){

    return apiPost(
        "/mealitems/addmealitem",
        payload
    )

}


async function getTodayNutrition(){

    return apiGet(
        `/meals/gettodaynutrition?time_zone=${encodeURIComponent(getUserTimeZone())}`
    )

}