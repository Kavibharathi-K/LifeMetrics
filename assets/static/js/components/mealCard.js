function renderMealCard(title, meal){

    const cards =
    document.querySelectorAll(".meal-card")

    cards.forEach(card => {

        const heading =
        card.querySelector("h2")

        if(heading.innerText !== title)
            return

        const mealContainer = card.querySelector(".meal-foods")
        if(!mealContainer) return


        /*
        remove previous render
        */

        mealContainer.innerHTML = ""


        /*
        scrollable food container
        */

        const list =
        document.createElement("div")

        list.className =
        "meal-food-list"


        const hero =
        document.createElement("div")

        hero.className =
        "meal-hero"

        const heroValue =
        document.createElement("div")
        heroValue.className = "meal-hero-value"
        heroValue.textContent =
        Math.round(meal.totals.calories).toString()

        const heroLabel =
        document.createElement("div")
        heroLabel.className = "meal-hero-label"
        heroLabel.textContent = "kcal today"

        hero.appendChild(heroValue)
        hero.appendChild(heroLabel)

        /*
        if no foods
        */

        if(!meal.foods || meal.foods.length === 0){

            const empty =
            document.createElement("div")
            empty.className = "meal-empty"
            empty.textContent = "No foods added yet"
            list.appendChild(empty)

        }


        /*
        render foods
        */

        else{

            meal.foods.forEach(food => {

                const row =
                document.createElement("div")

                row.className =
                "meal-food-row"


                const details =
                document.createElement("div")

                const name =
                document.createElement("div")
                name.className = "meal-food-name"
                name.textContent = food.name

                const quantity =
                document.createElement("div")
                quantity.className = "meal-food-qty"
                quantity.textContent =
                    `${food.quantity} ${food.unit}`

                details.appendChild(name)
                details.appendChild(quantity)

                const calories =
                document.createElement("div")
                calories.className = "meal-food-cal"
                calories.textContent =
                    `${Math.round(food.calories)} kcal`

                row.appendChild(details)
                row.appendChild(calories)


                list.appendChild(row)

            })

        }



        /*
        total section
        */

        const total =
        document.createElement("div")

        total.className =
        "meal-total"

        const totalLabel =
        document.createElement("div")
        totalLabel.textContent = "Total Foods"

        const totalCount =
        document.createElement("div")
        totalCount.textContent =
            (meal.foods ? meal.foods.length : 0).toString()

        total.appendChild(totalLabel)
        total.appendChild(totalCount)



       mealContainer.appendChild(hero)
       mealContainer.appendChild(list)
       mealContainer.appendChild(total)

    })

}