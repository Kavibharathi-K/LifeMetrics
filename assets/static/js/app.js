window.onload = function(){

    initializeTheme()

    const logoutButton =

    document.getElementById("logoutButton")

    if(logoutButton){

        logoutButton.addEventListener(

            "click",

            function(){

                logout()

                window.location.href = "/login"

            }

        )

    }

    const subPage =

    document.body.dataset.subpage

    console.log(

        "SubPage:",

        subPage

    )

    if(

    subPage === "today" ||

    subPage === "goals" ||

    subPage === "foods" ||

    subPage === "meals" ||

    subPage === "workout"

    || subPage === "health-overview"

    || subPage === "health-activity"

    || subPage === "health-sleep"

    || subPage === "health-vitals"

){

    if(!isAuthenticated()){

        window.location.href = "/login"

        return

    }

}


    if(subPage === "today"){

        loadTodayNutrition()

        return

    }


    if(subPage === "goals"){

        loadGoals()

        const form =
        document.getElementById(
            "goals-form"
        )

        if(form){

            form.addEventListener(
                "submit",
                submitGoals
            )

        }

        return

    }


    if(subPage === "foods"){

        loadFoods()

    }


    if(subPage === "meals"){

        loadMeals()

    }


    if(subPage === "workout"){

        initializeWorkoutPage()

    }

    if(subPage === "health-overview"){

        initializeHealthOverview()

    }

    if(subPage === "health-activity"){

        initializeHealthActivity()

    }

    if(subPage === "health-sleep"){

        initializeHealthSleep()

    }

    if(subPage === "health-vitals"){

        initializeHealthVitals()

    }

}
