let selectedFood = null
let searchResults = []
let debounceTimer = null

async function loadFoods(){

    try{

        const foods =
        await getFoods()

        const tableBody =
        document.querySelector(
            "#foodTable tbody"
        )

        tableBody.innerHTML = ""

        foods.forEach(food => {
            const row = document.createElement("tr")
            const values = [
                food.name,
                `${food.base_quantity} ${food.measurement_type}`,
                food.calories || 0,
                food.protein || 0,
                food.carbs || 0,
                food.fat || 0,
                food.fiber || 0
            ]

            values.forEach(value => {
                const cell = document.createElement("td")
                cell.textContent = value
                row.appendChild(cell)
            })

            tableBody.appendChild(row)
        })

        setFoodPageMessage("")
        return true

    }
    catch(error){

        console.error(
            "Error loading foods:",
            error
        )
        setFoodPageMessage(
            error.message || "Unable to load foods.",
            "error"
        )
        return false

    }

}


function showFoodsView(){

    document.getElementById(
        "pageTitle"
    ).innerText =
    "Available Foods"

    document.getElementById(
        "foodsView"
    ).style.display =
    "block"

    document.getElementById(
        "mealsView"
    ).style.display =
    "none"

    loadFoods()

}

function openAddFoodModal() {

    const modal =
    document.getElementById(
        "addFoodModal"
    )

    modal.style.display = "flex"
    modal.setAttribute(
        "aria-hidden",
        "false"
    )

    const input =
    document.getElementById(
        "foodSearchInput"
    )

    input.focus()

}

function closeAddFoodModal() {

    const modal =
    document.getElementById(
        "addFoodModal"
    )

    modal.style.display = "none"
    modal.setAttribute(
        "aria-hidden",
        "true"
    )

    document.getElementById(
        "foodSearchInput"
    ).value = ""

    document.getElementById(
        "foodSearchResults"
    ).innerHTML = ""

    document.getElementById(
        "foodSearchMsg"
    ).textContent = ""

    selectedFood = null

    document.getElementById(
        "submitFoodBtn"
    ).disabled = true

}

function initializeFoodSearch() {

    const input =
    document.getElementById(
        "foodSearchInput"
    )

    if(!input){
        return
    }

    input.addEventListener(
        "input",
        function(){
            selectedFood = null
            document.getElementById(
                "submitFoodBtn"
            ).disabled = true
            document.getElementById(
                "foodSearchResults"
            ).innerHTML = ""
            document.getElementById(
                "foodSearchMsg"
            ).textContent = ""

            clearTimeout(
                debounceTimer
            )

            debounceTimer =
            setTimeout(
                async () => {

                    const query =
                    input.value.trim()

                    if(query.length < 2){

                        document.getElementById(
                            "foodSearchResults"
                        ).innerHTML = ""

                        return

                    }

                    await searchFoods(
                        query
                    )

                },
                400
            )

        }
    )

}

async function searchFoods(query){

    try{

        searchResults =
        await searchUSDAFoods(
            query
        )

        renderSearchResults()

    }
    catch(error){

        console.error(
            error
        )
        document.getElementById(
            "foodSearchMsg"
        ).textContent =
        error.message || "Food search failed."

    }

}

function renderSearchResults(){

    const container =
    document.getElementById(
        "foodSearchResults"
    )

    container.innerHTML = ""

    if(searchResults.length === 0){
        const empty =
        document.createElement("div")
        empty.textContent = "No matching foods found."
        container.appendChild(empty)
        return
    }

    searchResults.forEach(
        (
            food,
            index
        ) => {

            const div =
            document.createElement(
                "div"
            )

            div.className =
            "food-search-item"

            const name =
            document.createElement("strong")
            name.textContent = food.name

            const details =
            document.createElement("div")
            details.textContent =
                `${food.calories} kcal | ${food.protein} P | ` +
                `${food.carbs} C | ${food.fat} F`

            div.appendChild(name)
            div.appendChild(details)

            div.onclick =
            () => selectFood(
                index
            )

            container.appendChild(
                div
            )

        }
    )

}

function selectFood(index){

    selectedFood =
    searchResults[index]

    document
    .querySelectorAll(
        ".food-search-item"
    )
    .forEach(
        item =>
        item.classList.remove(
            "selected"
        )
    )

    document
    .querySelectorAll(
        ".food-search-item"
    )
    [index]
    .classList.add(
        "selected"
    )

    document.getElementById(
        "submitFoodBtn"
    ).disabled = false

}

// async function submitSelectedFood(){

//     console.log(
//         selectedFood
//     )

// }

async function submitSelectedFood() {

    if(!selectedFood){
        return
    }

    const button =
    document.getElementById("submitFoodBtn")
    button.disabled = true

    try{
        await createFood({
            name: selectedFood.name,
            measurement_type: selectedFood.measurement_type,
            base_quantity: selectedFood.base_quantity,
            calories: selectedFood.calories,
            protein: selectedFood.protein,
            carbs: selectedFood.carbs,
            fat: selectedFood.fat,
            fiber: selectedFood.fiber
        })

        closeAddFoodModal()
        const refreshed = await loadFoods()
        if(refreshed){
            setFoodPageMessage(
                "Food added successfully.",
                "success"
            )
        }
    }
    catch(error){
        document.getElementById(
            "foodSearchMsg"
        ).textContent =
        error.message || "Unable to add this food."
        button.disabled = false
    }
}


function setFoodPageMessage(message, type = ""){

    const element =
    document.getElementById("foodsPageMessage")

    if(!element){
        return
    }

    element.textContent = message
    element.className = "page-message"

    if(type){
        element.classList.add(type)
    }

}

document.addEventListener(
    "DOMContentLoaded",
    function(){

        initializeFoodSearch()

    }
)