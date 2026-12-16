let goalsData = null
let goalsLoadError = false


async function loadGoals(){

    try{

        const data =
        await getLatestGoals()

        if(!data){
            setGoalsPageMessage(
                "No goals are saved yet. Complete this form to personalize your nutrition targets."
            )
            return
        }

        document.querySelector(
            "[name=age]"
        ).value =
        data.age

        document.querySelector(
            "[name=gender]"
        ).value =
        data.gender.toLowerCase()

        document.querySelector(
            "[name=height_cm]"
        ).value =
        data.height_cm

        document.querySelector(
            "[name=weight_kg]"
        ).value =
        data.weight_kg

        document.querySelector(
            "[name=activity_level]"
        ).value =
        data.activity_level

        document.querySelector(
            "[name=fiber_goal]"
        ).value =
        data.fiber_goal || 35

        setGoalsPageMessage("")
    }
    catch(err){

        console.error(
            "Failed to load goals",
            err
        )
        setGoalsPageMessage(
            err.message || "Unable to load saved goals.",
            "error"
        )

    }

}


async function submitGoals(event){

    event.preventDefault()

    const form =
    document.getElementById(
        "goals-form"
    )

    const data = {

        age:
        Number(form.age.value),

        gender:
        form.gender.value,

        height_cm:
        Number(
            form.height_cm.value
        ),

        weight_kg:
        Number(
            form.weight_kg.value
        ),

        activity_level:
        form.activity_level.value,

        fiber_goal:
        Number(form.fiber_goal.value)

    }


    try{

        const result =
        await saveGoals(data)

        document.getElementById("goals-result").textContent =
            `Targets saved: ${result.maintenance_calories} kcal, ` +
            `${result.protein_goal} g protein, ${result.carb_goal} g carbs, ` +
            `${result.fat_goal} g fat, ${result.fiber_goal} g fiber.`

        setGoalsPageMessage(
            "Your goals were saved successfully.",
            "success"
        )

    }
    catch(err){

        console.error(
            "Failed to save goals",
            err
        )
        setGoalsPageMessage(
            err.message || "Unable to save your goals.",
            "error"
        )

    }

}


async function loadMacroGoals(){

    goalsData = null
    goalsLoadError = false

    try{

        const data =
        await getLatestGoals()

        if(!data){
            goalsData = null
            return
        }

        goalsData = {

            calories:
            data.maintenance_calories,

            protein:
            data.protein_goal,

            carbs:
            data.carb_goal,

            fat:
            data.fat_goal,

            fiber:
            data.fiber_goal

        }

    }
    catch(err){

        console.error(
            "Failed to load macro goals",
            err
        )
        goalsLoadError = true

    }

}


function setGoalsPageMessage(
    message,
    type = ""
){

    const element =
    document.getElementById(
        "goalsPageMessage"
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