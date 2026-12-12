let healthActivityPeriod = "week"
let healthActivityMetric = "steps"
let healthActivityData = []
let healthActivityTrends = null
let healthActivityLoadVersion = 0
let healthActivitySelectedDay = ""
let healthActivityDayLoadVersion = 0

const healthActivityMetricConfig = {
    steps: {
        label: "Steps",
        field: "steps",
        unit: "steps",
        format: value => value
    },
    distance_meters: {
        label: "Distance",
        field: "distance_meters",
        unit: "km",
        format: value => value / 1000
    },
    active_energy_kcal: {
        label: "Active energy",
        field: "active_energy_kcal",
        unit: "kcal",
        format: value => value
    },
    active_minutes: {
        label: "Active minutes",
        field: "active_minutes",
        unit: "min",
        format: value => value
    },
    total_calories_kcal: {
        label: "Total calories",
        field: "total_calories_kcal",
        unit: "kcal",
        format: value => value
    }
}


function initializeHealthActivity(){

    const syncButton =
    document.getElementById(
        "healthActivitySyncButton"
    )

    const connectButton =
    document.getElementById(
        "healthActivityConnectButton"
    )

    const metricSelect =
    document.getElementById(
        "activityChartMetric"
    )

    if(!syncButton || !connectButton || !metricSelect){
        return
    }

    syncButton.addEventListener(
        "click",
        syncHealthActivity
    )

    connectButton.addEventListener(
        "click",
        startHealthActivityConnection
    )

    document
    .querySelectorAll(
        "[data-activity-period]"
    )
    .forEach(
        button => {
            button.addEventListener(
                "click",
                function(){
                    const period =
                    button.dataset.activityPeriod

                    if(period !== "week" && period !== "month"){
                        return
                    }

                    healthActivityPeriod = period
                    updateHealthActivityPeriodButtons()
                    loadHealthActivity()
                }
            )
        }
    )

    metricSelect.addEventListener(
        "change",
        function(){
            if(
                !Object.prototype.hasOwnProperty.call(
                    healthActivityMetricConfig,
                    metricSelect.value
                )
            ){
                return
            }

            healthActivityMetric = metricSelect.value
            renderActivityPageChart()
        }
    )

    loadHealthActivity()

}


async function loadHealthActivity(){

    const loadVersion =
    ++healthActivityLoadVersion

    const chartStatus =
    document.getElementById(
        "activityChartStatus"
    )

    chartStatus.textContent =
    "Loading activity history..."

    setHealthActivityMessage("")

    const [connectionResult, trendsResult] =
    await Promise.allSettled([
        getGoogleHealthConnection(),
        getActivityTrends(healthActivityPeriod)
    ])

    if(loadVersion !== healthActivityLoadVersion){
        return
    }

    if(connectionResult.status === "fulfilled"){
        renderHealthActivityConnection(
            connectionResult.value
        )
    }
    else{
        console.error(
            "Failed to load Google Health connection status:",
            connectionResult.reason
        )
        renderHealthActivityConnectionError()
    }

    if(trendsResult.status === "rejected"){
        console.error(
            "Failed to load activity trends:",
            trendsResult.reason
        )
        healthActivityData = []
        healthActivityTrends = null
        renderHealthActivitySummary([])
        renderHealthActivityComparisons(null)
        renderActivityPageChart()
        renderHealthActivityDayUnavailable(
            "Activity period could not be loaded."
        )
        setHealthActivityMessage(
            getHealthActivityErrorMessage(
                trendsResult.reason,
                "Could not load activity trends."
            ),
            "error"
        )
        return false
    }

    healthActivityTrends =
    trendsResult.value

    document.getElementById(
        "activityDateRange"
    ).textContent =
    `${formatHealthChartDate(healthActivityTrends.from)} – ${formatHealthChartDate(healthActivityTrends.to)}`

    document.getElementById(
        "activityComparisonSubtitle"
    ).textContent =
    healthActivityPeriod === "week"
        ? "This week to date compared with the previous full week."
        : "Last 30 days compared with the previous 30 days."

    let history
    try{
        history = await getActivityHistory(
            healthActivityTrends.from,
            healthActivityTrends.to
        )
    }
    catch(error){
        if(loadVersion !== healthActivityLoadVersion){
            return
        }

        console.error(
            "Failed to load activity history:",
            error
        )
        healthActivityData = []
        renderHealthActivitySummary([])
        renderHealthActivityComparisons(healthActivityTrends)
        renderActivityPageChart()
        renderHealthActivityDayUnavailable(
            "Daily activity history could not be loaded."
        )
        setHealthActivityMessage(
            getHealthActivityErrorMessage(
                error,
                "Could not load daily activity history."
            ),
            "error"
        )
        return false
    }

    if(loadVersion !== healthActivityLoadVersion){
        return
    }

    healthActivityData =
    Array.isArray(history)
        ? history
        : []

    renderHealthActivitySummary(
        healthActivityData
    )

    renderHealthActivityComparisons(
        healthActivityTrends
    )

    renderActivityPageChart()

    const datesWithData =
    healthActivityData
    .filter(
        item => {
            return item.date &&
                Object.values(
                    healthActivityMetricConfig
                ).some(
                    config =>
                    hasActivityMetric(item, config.field)
                )
        }
    )
    .map(
        item =>
        item.date.slice(0, 10)
    )
    .sort()

    if(datesWithData.length === 0){
        healthActivitySelectedDay = ""
        renderHealthActivityDayUnavailable(
            "No activity data is available for this period yet."
        )
        return true
    }

    const selectedDate =
    datesWithData.includes(
        healthActivitySelectedDay
    )
        ? healthActivitySelectedDay
        : datesWithData[datesWithData.length - 1]

    await loadHealthActivityDay(
        selectedDate,
        loadVersion
    )

    return true

}


function renderHealthActivityConnection(connection){

    if(isGoogleHealthReauthorizationRequired(connection)){
        markGoogleHealthReauthorizationRequired()
        return
    }

    const connected =
    Boolean(connection && connection.connected)

    document.getElementById(
        "healthActivityConnectionTitle"
    ).textContent =
    connected
        ? "Google Health connected"
        : "Connect Google Health"

    document.getElementById(
        "healthActivityConnectionDescription"
    ).textContent =
    connected
        ? "Your synced activity data is shown below."
        : "Connect your account to sync activity data."

    document.getElementById(
        "healthActivityConnectButton"
    ).hidden = connected

    document.getElementById(
        "healthActivityConnectedBadge"
    ).hidden = !connected

    document.getElementById(
        "healthActivitySyncButton"
    ).disabled = !connected

    document.getElementById(
        "healthActivityConnectionCard"
    ).classList.toggle(
        "is-connected",
        connected
    )

}


function renderHealthActivityConnectionError(){

    document.getElementById(
        "healthActivityConnectionTitle"
    ).textContent =
    "Google Health connection status unavailable"

    document.getElementById(
        "healthActivityConnectionDescription"
    ).textContent =
    "Could not check the connection. Please retry."

    document.getElementById(
        "healthActivityConnectButton"
    ).hidden = true

    document.getElementById(
        "healthActivityConnectedBadge"
    ).hidden = true

    document.getElementById(
        "healthActivitySyncButton"
    ).disabled = true

    document.getElementById(
        "healthActivityConnectionCard"
    ).classList.remove(
        "is-connected"
    )

}


function renderHealthActivitySummary(history){

    const sums = {
        steps: 0,
        distance_meters: 0,
        active_energy_kcal: 0,
        active_minutes: 0,
        total_calories_kcal: 0
    }

    const counts = {
        steps: 0,
        distance_meters: 0,
        active_energy_kcal: 0,
        active_minutes: 0,
        total_calories_kcal: 0
    }

    history.forEach(
        item => {
            Object.keys(sums).forEach(
                key => {
                    if(!hasActivityMetric(item, key)){
                        return
                    }

                    sums[key] += Number(item[key])
                    counts[key] += 1
                }
            )
        }
    )

    setHealthActivityValue(
        "activityTotalSteps",
        sums.steps,
        counts.steps,
        "steps"
    )

    setHealthActivityValue(
        "activityAverageSteps",
        counts.steps > 0
            ? sums.steps / counts.steps
            : null,
        counts.steps > 0 ? 1 : 0,
        "avg / day"
    )

    setHealthActivityValue(
        "activityTotalDistance",
        sums.distance_meters / 1000,
        counts.distance_meters,
        "km",
        2
    )

    setHealthActivityValue(
        "activityTotalEnergy",
        sums.active_energy_kcal,
        counts.active_energy_kcal,
        "kcal"
    )

    setHealthActivityValue(
        "activityTotalMinutes",
        sums.active_minutes,
        counts.active_minutes,
        "min"
    )

    setHealthActivityValue(
        "activityTotalCalories",
        sums.total_calories_kcal,
        counts.total_calories_kcal,
        "kcal"
    )

}


function setHealthActivityValue(
    elementId,
    value,
    valueCount,
    unit,
    maximumFractionDigits = 0
){

    const element =
    document.getElementById(elementId)

    if(valueCount === 0 || !Number.isFinite(value)){
        element.textContent = "—"
        return
    }

    const formatted =
    new Intl.NumberFormat(
        undefined,
        {maximumFractionDigits}
    ).format(value)

    element.textContent =
    `${formatted} ${unit}`

}


function renderActivityPageChart(){

    const chart =
    document.getElementById(
        "activityChart"
    )

    const status =
    document.getElementById(
        "activityChartStatus"
    )

    const config =
    healthActivityMetricConfig[healthActivityMetric]

    document.getElementById(
        "activityChartSubtitle"
    ).textContent =
    `${config.label} by day · select a point to view daily details`

    chart.replaceChildren()

    const valuesByDate = new Map()
    healthActivityData.forEach(
        item => {
            if(!item.date){
                return
            }

            const value =
            hasActivityMetric(item, config.field)
                ? config.format(Number(item[config.field]))
                : null

            valuesByDate.set(
                item.date.slice(0, 10),
                Number.isFinite(value)
                    ? value
                    : null
            )
        }
    )

    const from = healthActivityTrends && healthActivityTrends.from
    const to = healthActivityTrends && healthActivityTrends.to

    if(!from || !to){
        status.textContent =
        "Activity chart could not be loaded."
        return
    }

    const dates =
    getHealthDatesInRange(from, to)

    const values =
    dates.map(
        date => ({
            date,
            value: valuesByDate.get(date) ?? null
        })
    )

    const hasData =
    values.some(
        item =>
        item.value !== null &&
        item.value !== undefined
    )

    if(!hasData){
        status.textContent =
        "No activity data is available for this period yet."
        return
    }

    status.textContent = ""

    const svgNS =
    "http://www.w3.org/2000/svg"

    const chartWidth =
    Math.max(
        680,
        dates.length * 38
    )

    const chartHeight = 250
    const left = 58
    const right = 18
    const top = 18
    const bottom = 38
    const plotWidth = chartWidth - left - right
    const plotHeight = chartHeight - top - bottom

    const maximum =
    Math.max(
        ...values.map(item => Number(item.value) || 0),
        1
    )

    const axisMaximum =
    Math.ceil(maximum / 3 / metricAxisStep(config)) *
    metricAxisStep(config) * 3

    const svg =
    document.createElementNS(
        svgNS,
        "svg"
    )

    svg.setAttribute(
        "viewBox",
        `0 0 ${chartWidth} ${chartHeight}`
    )
    svg.setAttribute("width", chartWidth)
    svg.setAttribute("height", chartHeight)
    svg.setAttribute("role", "img")
    svg.setAttribute(
        "aria-label",
        `Daily ${config.label.toLowerCase()} from ${formatHealthChartDate(from)} to ${formatHealthChartDate(to)}`
    )

    for(let tick = 0; tick <= 3; tick++){
        const y =
        top + plotHeight -
        (tick / 3 * plotHeight)

        const gridline =
        document.createElementNS(
            svgNS,
            "line"
        )
        gridline.setAttribute("x1", left)
        gridline.setAttribute("x2", chartWidth - right)
        gridline.setAttribute("y1", y)
        gridline.setAttribute("y2", y)
        gridline.setAttribute("class", "health-chart-gridline")
        svg.appendChild(gridline)

        const label =
        document.createElementNS(
            svgNS,
            "text"
        )
        label.setAttribute("x", left - 10)
        label.setAttribute("y", y + 4)
        label.setAttribute("text-anchor", "end")
        label.setAttribute("class", "health-chart-axis-label")
        label.textContent =
        formatActivityAxisValue(
            tick * axisMaximum / 3,
            config
        )
        svg.appendChild(label)
    }

    const slotWidth =
    plotWidth / values.length

    const points =
    values.map(
        (item, index) => {
            const x =
            left + index * slotWidth +
            slotWidth / 2

            const y =
            top + plotHeight -
            ((Number(item.value) || 0) / axisMaximum * plotHeight)

            return {
                ...item,
                x,
                y,
                hasData:
                item.value !== null &&
                item.value !== undefined
            }
        }
    )

    const segments = []
    let segment = []
    points.forEach(
        point => {
            if(point.hasData){
                segment.push(point)
                return
            }

            if(segment.length > 0){
                segments.push(segment)
                segment = []
            }
        }
    )
    if(segment.length > 0){
        segments.push(segment)
    }

    segments.forEach(
        pointsInSegment => {
            const path =
            document.createElementNS(
                svgNS,
                "path"
            )

            path.setAttribute(
                "d",
                pointsInSegment
                .map(
                    (point, index) =>
                    `${index === 0 ? "M" : "L"} ${point.x} ${point.y}`
                )
                .join(" ")
            )
            path.setAttribute("class", "health-chart-line")
            svg.appendChild(path)
        }
    )

    points.forEach(
        (point, index) => {
            if(point.hasData){
                const circle =
                document.createElementNS(
                    svgNS,
                    "circle"
                )

                circle.setAttribute("cx", point.x)
                circle.setAttribute("cy", point.y)
                circle.setAttribute("r", "4")
                circle.setAttribute(
                    "class",
                    point.date === healthActivitySelectedDay
                        ? "health-chart-point is-selected"
                        : "health-chart-point"
                )
                circle.setAttribute("role", "button")
                circle.setAttribute("tabindex", "0")
                circle.setAttribute(
                    "aria-label",
                    `${formatHealthChartDate(point.date)}: ${formatActivityAxisValue(point.value, config)}. Select for details.`
                )
                circle.addEventListener(
                    "click",
                    () => loadHealthActivityDay(point.date)
                )
                circle.addEventListener(
                    "keydown",
                    event => {
                        if(event.key === "Enter" || event.key === " "){
                            event.preventDefault()
                            loadHealthActivityDay(point.date)
                        }
                    }
                )

                const title =
                document.createElementNS(
                    svgNS,
                    "title"
                )
                title.textContent =
                `${formatHealthChartDate(point.date)}: ${formatActivityAxisValue(point.value, config)}`
                circle.appendChild(title)
                svg.appendChild(circle)
            }

            const shouldLabel =
            healthActivityPeriod === "week" ||
            index === 0 ||
            index === points.length - 1 ||
            index % 5 === 0

            if(shouldLabel){
                const label =
                document.createElementNS(
                    svgNS,
                    "text"
                )
                label.setAttribute("x", point.x)
                label.setAttribute("y", chartHeight - 10)
                label.setAttribute("text-anchor", "middle")
                label.setAttribute("class", "health-chart-axis-label")
                label.textContent =
                healthActivityPeriod === "week"
                    ? new Intl.DateTimeFormat(
                        undefined,
                        {weekday: "short", timeZone: "UTC"}
                    ).format(
                        new Date(`${point.date}T00:00:00Z`)
                    )
                    : formatHealthChartDate(point.date)

                svg.appendChild(label)
            }
        }
    )

    chart.appendChild(svg)

}


function metricAxisStep(config){

    if(config.field === "steps"){
        return 1000
    }

    if(config.field === "distance_meters"){
        return 1
    }

    if(config.field === "active_minutes"){
        return 15
    }

    return 100

}


function formatActivityAxisValue(value, config){

    const formatted =
    new Intl.NumberFormat(
        undefined,
        {
            maximumFractionDigits:
            config.field === "distance_meters"
                ? 1
                : 0,
            notation:
            config.field === "steps"
                ? "compact"
                : "standard"
        }
    ).format(value)

    return `${formatted} ${config.unit}`

}


function renderHealthActivityComparisons(trends){

    if(!trends){
        setHealthActivityComparison(
            "activityStepsChange",
            "activityStepsComparison",
            null,
            null,
            "steps"
        )
        setHealthActivityComparison(
            "activityDistanceChange",
            "activityDistanceComparison",
            null,
            null,
            "km"
        )
        setHealthActivityComparison(
            "activityEnergyChange",
            "activityEnergyComparison",
            null,
            null,
            "kcal"
        )
        return
    }

    setHealthActivityComparison(
        "activityStepsChange",
        "activityStepsComparison",
        trends.current && trends.current.total_steps,
        trends.previous && trends.previous.total_steps,
        "steps"
    )
    setHealthActivityComparison(
        "activityDistanceChange",
        "activityDistanceComparison",
        trends.current && trends.current.total_distance_km,
        trends.previous && trends.previous.total_distance_km,
        "km"
    )
    setHealthActivityComparison(
        "activityEnergyChange",
        "activityEnergyComparison",
        trends.current && trends.current.total_active_energy_kcal,
        trends.previous && trends.previous.total_active_energy_kcal,
        "kcal"
    )

}


function setHealthActivityComparison(
    valueElementId,
    detailElementId,
    currentValue,
    previousValue,
    unit
){

    const valueElement =
    document.getElementById(valueElementId)

    const detailElement =
    document.getElementById(detailElementId)

    valueElement.classList.remove(
        "positive",
        "negative"
    )

    if(
        currentValue === null ||
        currentValue === undefined ||
        previousValue === null ||
        previousValue === undefined ||
        !Number.isFinite(Number(currentValue)) ||
        !Number.isFinite(Number(previousValue)) ||
        Number(previousValue) <= 0
    ){
        valueElement.textContent = "—"
        detailElement.textContent = "No previous-period data"
        return
    }

    const change =
    (Number(currentValue) - Number(previousValue)) /
    Number(previousValue) * 100

    const direction =
    change > 0
        ? "↑"
        : change < 0
            ? "↓"
            : "→"

    if(change > 0){
        valueElement.classList.add("positive")
    }
    else if(change < 0){
        valueElement.classList.add("negative")
    }

    valueElement.textContent =
    `${direction} ${Math.abs(change).toFixed(1)}%`

    const formatter =
    new Intl.NumberFormat(
        undefined,
        {maximumFractionDigits: unit === "km" ? 1 : 0}
    )

    detailElement.textContent =
    `${formatter.format(Number(currentValue))} ${unit} vs ${formatter.format(Number(previousValue))} ${unit}`

}


async function loadHealthActivityDay(
    date,
    loadVersion = healthActivityLoadVersion
){

    if(!date){
        return
    }

    healthActivitySelectedDay = date
    const dayLoadVersion =
    ++healthActivityDayLoadVersion

    document.getElementById(
        "activitySelectedDate"
    ).textContent =
    formatHealthChartDate(date)

    document.getElementById(
        "activityDayStatus"
    ).textContent =
    "Loading selected-day details..."

    try{
        const activity =
        await getDailyActivity(date)

        if(
            loadVersion !== healthActivityLoadVersion ||
            dayLoadVersion !== healthActivityDayLoadVersion
        ){
            return
        }

        renderHealthActivityDay(activity)
    }
    catch(error){
        if(
            loadVersion !== healthActivityLoadVersion ||
            dayLoadVersion !== healthActivityDayLoadVersion
        ){
            return
        }

        console.error(
            `Failed to load activity for ${date}:`,
            error
        )

        renderHealthActivityDayUnavailable(
            error.message ||
            "Could not load this day's activity details."
        )
    }

    renderActivityPageChart()

}


function renderHealthActivityDay(activity){

    document.getElementById(
        "activityDayStatus"
    ).textContent = ""

    document.getElementById(
        "activityDaySteps"
    ).textContent =
    formatHealthActivityNumber(
        activity.steps,
        "steps"
    )

    document.getElementById(
        "activityDayDistance"
    ).textContent =
    formatHealthActivityNumber(
        activity.distance_meters,
        "km",
        value => value / 1000,
        2
    )

    document.getElementById(
        "activityDayEnergy"
    ).textContent =
    formatHealthActivityNumber(
        activity.active_energy_kcal,
        "kcal"
    )

    document.getElementById(
        "activityDayMinutes"
    ).textContent =
    formatHealthActivityNumber(
        activity.active_minutes,
        "min"
    )

    document.getElementById(
        "activityDayCalories"
    ).textContent =
    formatHealthActivityNumber(
        activity.total_calories_kcal,
        "kcal"
    )

}


function renderHealthActivityDayUnavailable(message){

    document.getElementById(
        "activityDayStatus"
    ).textContent = message

    const dayFieldIDs = [
        "activityDaySteps",
        "activityDayDistance",
        "activityDayEnergy",
        "activityDayMinutes",
        "activityDayCalories"
    ]

    dayFieldIDs.forEach(
        elementId => {
            document.getElementById(
                elementId
            ).textContent = "—"
        }
    )

}


function formatHealthActivityNumber(
    value,
    unit,
    transform = value => value,
    maximumFractionDigits = 0
){

    if(value === null || value === undefined){
        return "—"
    }

    const number =
    Number(value)

    if(!Number.isFinite(number)){
        return "—"
    }

    const formatted =
    new Intl.NumberFormat(
        undefined,
        {maximumFractionDigits}
    ).format(
        transform(number)
    )

    return `${formatted} ${unit}`

}


function hasActivityMetric(activity, key){

    return activity &&
        activity[key] !== null &&
        activity[key] !== undefined &&
        Number.isFinite(Number(activity[key]))

}


function updateHealthActivityPeriodButtons(){

    document
    .querySelectorAll(
        "[data-activity-period]"
    )
    .forEach(
        button => {
            const active =
            button.dataset.activityPeriod ===
            healthActivityPeriod

            button.classList.toggle(
                "active",
                active
            )

            button.setAttribute(
                "aria-pressed",
                String(active)
            )
        }
    )

}


async function startHealthActivityConnection(event){

    event.preventDefault()

    const button =
    document.getElementById(
        "healthActivityConnectButton"
    )

    button.setAttribute(
        "aria-busy",
        "true"
    )

    setHealthActivityMessage(
        "Starting Google Health connection..."
    )

    try{
        const result =
        await startGoogleHealthConnection()

        const authorizationURL =
        new URL(result.authorization_url)

        if(
            authorizationURL.protocol !== "https:" ||
            authorizationURL.hostname !== "accounts.google.com"
        ){
            throw new Error(
                "Google returned an unexpected authorization URL."
            )
        }

        window.location.assign(
            authorizationURL.href
        )
    }
    catch(error){
        console.error(
            "Failed to start Google Health connection:",
            error
        )

        button.removeAttribute(
            "aria-busy"
        )

        setHealthActivityMessage(
            error.message ||
            "Could not start Google Health connection.",
            "error"
        )
    }

}


async function syncHealthActivity(){

    const button =
    document.getElementById(
        "healthActivitySyncButton"
    )

    button.disabled = true
    button.textContent = "Syncing..."

    setHealthActivityMessage(
        "Syncing activity from Google Health..."
    )

    try{
        await syncDailyActivity()
        const refreshed =
        await loadHealthActivity()

        if(!refreshed){
            throw new Error(
                "Activity synced, but the latest data could not be reloaded."
            )
        }

        button.disabled = true

        setHealthActivityMessage(
            "Activity data synced successfully.",
            "success"
        )
    }
    catch(error){
        console.error(
            "Failed to sync activity:",
            error
        )

        if(error && error.reauthorizationRequired){
            markGoogleHealthReauthorizationRequired()
        }

        setHealthActivityMessage(
            getHealthActivityErrorMessage(
                error,
                "Could not sync activity data."
            ),
            "error"
        )
    }
    finally{
        button.textContent = "↻ Sync activity"
        button.disabled =
        document.getElementById(
            "healthActivityConnectedBadge"
        ).hidden
    }

}


function getHealthActivityErrorMessage(
    error,
    fallback
){

    return error instanceof Error && error.message
        ? error.message
        : fallback

}


function setHealthActivityMessage(
    message,
    type = ""
){

    const element =
    document.getElementById(
        "healthActivityMessage"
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
