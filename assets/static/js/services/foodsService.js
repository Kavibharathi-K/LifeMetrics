async function getFoods(){

    return apiGet("/foods/listfoods")

}


async function createFood(food){

    return apiPost(
        "/foods/addfood",
        food
    )

}


async function searchUSDAFoods(query) {

    return apiGet(
        `/usda/searchfoods?query=${encodeURIComponent(query)}`
    )

}