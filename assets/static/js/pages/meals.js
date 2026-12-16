let selectedMealType = ""


function showMealsView(){

    document.getElementById(
        "pageTitle"
    ).innerText =
    "Meals"

    document.getElementById(
        "foodsView"
    ).style.display =
    "none"

    document.getElementById(
        "mealsView"
    ).style.display =
    "block"

}


function openMealModal(mealType){

    selectedMealType = mealType

    document.getElementById(
        "mealModalTitle"
    ).innerText =
    "Add food to " + mealType

    setMealModalMessage("")

    document.getElementById(
        "foodNameInput"
    ).value = ""

    document.getElementById(
        "quantityInput"
    ).value = ""

    const modal =
    document.getElementById(
        "mealModal"
    )

    modal.style.display = "flex"
    modal.setAttribute(
        "aria-hidden",
        "false"
    )

}


function closeMealModal(){

    const modal =
    document.getElementById(
        "mealModal"
    )

    modal.style.display = "none"
    modal.setAttribute(
        "aria-hidden",
        "true"
    )

}


async function submitMealItem(){

    const foodName =
    document.getElementById(
        "foodNameInput"
    ).value.trim()

    const quantity =
    Number(document.getElementById(
        "quantityInput"
    ).value)

    const measurementType =
    document.getElementById(
        "measurementTypeInput"
    ).value


    if(!foodName || !Number.isFinite(quantity) || quantity <= 0){
        setMealModalMessage(
            "Enter a food name and a quantity greater than zero.",
            "error"
        )
        return
    }


    try{

        const payload = {

            meal_type:
            selectedMealType,

            food_name:
            foodName,

            quantity,

            measurement_type:
            measurementType,

            time_zone:
            getUserTimeZone()

        }


        await addMealItem(payload)

        closeMealModal()
        await loadMeals()
        setMealsPageMessage(
            "Food logged successfully.",
            "success"
        )

    }
    catch(err){

        console.error(err)
        setMealModalMessage(
            err.message || "Unable to log this food.",
            "error"
        )
    }

}


async function loadMeals(){

    try{

        const today = getUserLocalDate()

        const data =
        await getMealsByDate(today)

        renderMealCard(
            "Breakfast",
            data.breakfast
        )

        renderMealCard(
            "Lunch",
            data.lunch
        )

        renderMealCard(
            "Dinner",
            data.dinner
        )

        renderMealCard(
            "Snacks",
            data.snack
        )

    }
    catch(err){

        console.error(
            "Failed loading meals",
            err
        )
        setMealsPageMessage(
            err.message || "Unable to load meals.",
            "error"
        )

    }

}


function setMealsPageMessage(
    message,
    type = ""
){

    const element =
    document.getElementById(
        "mealsPageMessage"
    )

    if(!element){
        return
    }

    element.textContent = message
    element.className = "page-message"

    if(type){
        element.classList.add(type)
    }

}


function setMealModalMessage(message, type = ""){

    const element =
    document.getElementById("mealSuccessMsg")

    if(!element){
        return
    }

    element.textContent = message
    element.className = "page-form-error success-msg"

    if(type){
        element.classList.add(type)
    }

}