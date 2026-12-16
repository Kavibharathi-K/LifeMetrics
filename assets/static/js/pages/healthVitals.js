let healthVitalsPeriod = "week"
let healthVitalsMetric = "resting_heart_rate_bpm"
let healthVitalsHistory = []
let healthVitalsTrends = null
let healthVitalsSelectedDate = ""
let healthVitalsLoadVersion = 0
let healthVitalsDayLoadVersion = 0

const healthVitalsMetrics = {
    resting_heart_rate_bpm: {
        label: "Resting heart rate",
        unit: "bpm",
        averageField: "average_resting_heart_rate_bpm",
        comparisonField: "resting_heart_rate_change_percent",
        selectedValueId: "vitalsSelectedRestingHeartRate",
        summaryValueId: "vitalsAverageRestingHeartRate",
        changeValueId: "vitalsRestingHeartRateChange",
        comparisonValueId: "vitalsRestingHeartRateComparison",
        lowerIsBetter: true
    },
    hrv_ms: {
        label: "Heart rate variability",
        unit: "ms",
        averageField: "average_hrv_ms",
        comparisonField: "hrv_change_percent",
        selectedValueId: "vitalsSelectedHRV",
        summaryValueId: "vitalsAverageHRV",
        changeValueId: "vitalsHRVChange",
        comparisonValueId: "vitalsHRVComparison"
    },
    heart_rate_zone_1_minutes: {
        label: "Zone 1",
        unit: "min",
        averageField: "average_heart_rate_zone_1_minutes",
        comparisonField: "heart_rate_zone_1_change_percent",
        selectedValueId: "vitalsSelectedZone1",
        summaryValueId: "vitalsAverageZone1",
        changeValueId: "vitalsZone1Change",
        comparisonValueId: "vitalsZone1Comparison",
        zone: true
    },
    heart_rate_zone_2_minutes: {
        label: "Zone 2",
        unit: "min",
        averageField: "average_heart_rate_zone_2_minutes",
        comparisonField: "heart_rate_zone_2_change_percent",
        selectedValueId: "vitalsSelectedZone2",
        summaryValueId: "vitalsAverageZone2",
        changeValueId: "vitalsZone2Change",
        comparisonValueId: "vitalsZone2Comparison",
        zone: true
    },
    heart_rate_zone_3_minutes: {
        label: "Zone 3",
        unit: "min",
        averageField: "average_heart_rate_zone_3_minutes",
        comparisonField: "heart_rate_zone_3_change_percent",
        selectedValueId: "vitalsSelectedZone3",
        summaryValueId: "vitalsAverageZone3",
        changeValueId: "vitalsZone3Change",
        comparisonValueId: "vitalsZone3Comparison",
        zone: true
    },
    heart_rate_zone_4_minutes: {
        label: "Zone 4",
        unit: "min",
        averageField: "average_heart_rate_zone_4_minutes",
        comparisonField: "heart_rate_zone_4_change_percent",
        selectedValueId: "vitalsSelectedZone4",
        summaryValueId: "vitalsAverageZone4",
        changeValueId: "vitalsZone4Change",
        comparisonValueId: "vitalsZone4Comparison",
        zone: true
    },
    heart_rate_zone_5_minutes: {
        label: "Zone 5",
        unit: "min",
        averageField: "average_heart_rate_zone_5_minutes",
        comparisonField: "heart_rate_zone_5_change_percent",
        selectedValueId: "vitalsSelectedZone5",
        summaryValueId: "vitalsAverageZone5",
        changeValueId: "vitalsZone5Change",
        comparisonValueId: "vitalsZone5Comparison",
        zone: true
    }
}


function initializeHealthVitals(){

    const syncButton =
    document.getElementById(
        "healthVitalsSyncButton"
    )

    const connectButton =
    document.getElementById(
        "healthVitalsConnectButton"
    )

    const metricSelect =
    document.getElementById(
        "vitalsChartMetric"
    )

    if(!syncButton || !connectButton || !metricSelect){
        return
    }

    syncButton.addEventListener(
        "click",
        syncHealthVitals
    )

    connectButton.addEventListener(
        "click",
        startHealthVitalsConnection
    )

    document
    .querySelectorAll(
        "[data-vitals-period]"
    )
    .forEach(
        button => {
            button.addEventListener(
                "click",
                function(){
                    const period =
                    button.dataset.vitalsPeriod

                    if(period !== "week" && period !== "month"){
                        return
                    }

                    healthVitalsPeriod = period
                    updateHealthVitalsPeriodButtons()
                    loadHealthVitals()
                }
            )
        }
    )

    metricSelect.addEventListener(
        "change",
        function(){
            if(
                !Object.prototype.hasOwnProperty.call(
                    healthVitalsMetrics,
                    metricSelect.value
                )
            ){
                return
            }

            healthVitalsMetric = metricSelect.value
            renderHealthVitalsChart()
        }
    )

    loadHealthVitals()

}


async function loadHealthVitals(){

    const loadVersion =
    ++healthVitalsLoadVersion

    document.getElementById(
        "vitalsChartStatus"
    ).textContent =
    "Loading vitals history..."

    setHealthVitalsMessage("")

    const [connectionResult, trendsResult] =
    await Promise.allSettled([
        getGoogleHealthConnection(),
        getVitalsTrends(healthVitalsPeriod)
    ])

    if(loadVersion !== healthVitalsLoadVersion){
        return false
    }

    if(connectionResult.status === "fulfilled"){
        renderHealthVitalsConnection(
            connectionResult.value
        )
    }
    else{
        console.error(
            "Failed to load Google Health connection status:",
            connectionResult.reason
        )
        renderHealthVitalsConnectionError()
    }

    if(trendsResult.status === "rejected"){
        console.error(
            "Failed to load vitals trends:",
            trendsResult.reason
        )
        healthVitalsHistory = []
        healthVitalsTrends = null
        renderHealthVitalsSummary(null, [])
        renderHealthVitalsComparisons(null)
        renderHealthVitalsChart()
        renderHealthVitalsDayUnavailable(
            "Vitals period could not be loaded."
        )
        setHealthVitalsMessage(
            getHealthVitalsErrorMessage(
                trendsResult.reason,
                "Could not load vitals trends."
            ),
            "error"
        )
        return false
    }

    healthVitalsTrends =
    trendsResult.value

    document.getElementById(
        "vitalsDateRange"
    ).textContent =
    `${formatHealthChartDate(healthVitalsTrends.from)} – ${formatHealthChartDate(healthVitalsTrends.to)}`

    document.getElementById(
        "vitalsComparisonSubtitle"
    ).textContent =
    healthVitalsPeriod === "week"
        ? "This week to date compared with the previous full week."
        : "Last 30 days compared with the previous 30 days."

    let history
    try{
        history = await getVitalsHistory(
            healthVitalsTrends.from,
            healthVitalsTrends.to
        )
    }
    catch(error){
        if(loadVersion !== healthVitalsLoadVersion){
            return false
        }

        console.error(
            "Failed to load vitals history:",
            error
        )
        healthVitalsHistory = []
        renderHealthVitalsSummary(
            healthVitalsTrends.current,
            []
        )
        renderHealthVitalsComparisons(
            healthVitalsTrends,
            []
        )
        renderHealthVitalsChart()
        renderHealthVitalsDayUnavailable(
            "Daily vitals history could not be loaded."
        )
        setHealthVitalsMessage(
            getHealthVitalsErrorMessage(
                error,
                "Could not load daily vitals history."
            ),
            "error"
        )
        return false
    }

    if(loadVersion !== healthVitalsLoadVersion){
        return false
    }

    healthVitalsHistory =
    Array.isArray(history)
        ? history
        : []

    renderHealthVitalsSummary(
        healthVitalsTrends.current,
        healthVitalsHistory
    )

    renderHealthVitalsComparisons(
        healthVitalsTrends,
        healthVitalsHistory
    )

    renderHealthVitalsChart()

    const datesWithVitals =
    healthVitalsHistory
    .filter(
        item =>
        item.date &&
        Object.keys(healthVitalsMetrics).some(
            field => hasHealthVitalsMetric(item, field)
        )
    )
    .map(
        item =>
        item.date.slice(0, 10)
    )
    .sort()

    if(datesWithVitals.length === 0){
        healthVitalsSelectedDate = ""
        renderHealthVitalsDayUnavailable(
            "No vitals data is available for this period yet."
        )
        return true
    }

    const selectedDate =
    datesWithVitals.includes(
        healthVitalsSelectedDate
    )
        ? healthVitalsSelectedDate
        : datesWithVitals[datesWithVitals.length - 1]

    await loadHealthVitalsDay(
        selectedDate,
        loadVersion
    )

    return true

}


function renderHealthVitalsConnection(connection){

    if(isGoogleHealthReauthorizationRequired(connection)){
        markGoogleHealthReauthorizationRequired()
        return
    }

    const connected =
    Boolean(connection && connection.connected)

    document.getElementById(
        "healthVitalsConnectionTitle"
    ).textContent =
    connected
        ? "Google Health connected"
        : "Connect Google Health"

    document.getElementById(
        "healthVitalsConnectionDescription"
    ).textContent =
    connected
        ? "Your synced vitals data is shown below."
        : "Connect your account to sync vitals data."

    document.getElementById(
        "healthVitalsConnectButton"
    ).hidden = connected

    document.getElementById(
        "healthVitalsConnectedBadge"
    ).hidden = !connected

    document.getElementById(
        "healthVitalsSyncButton"
    ).disabled = !connected

    document.getElementById(
        "healthVitalsConnectionCard"
    ).classList.toggle(
        "is-connected",
        connected
    )

}


function renderHealthVitalsConnectionError(){

    document.getElementById(
        "healthVitalsConnectionTitle"
    ).textContent =
    "Google Health connection status unavailable"

    document.getElementById(
        "healthVitalsConnectionDescription"
    ).textContent =
    "Could not check the connection. Please retry."

    document.getElementById(
        "healthVitalsConnectButton"
    ).hidden = true

    document.getElementById(
        "healthVitalsConnectedBadge"
    ).hidden = true

    document.getElementById(
        "healthVitalsSyncButton"
    ).disabled = true

    document.getElementById(
        "healthVitalsConnectionCard"
    ).classList.remove(
        "is-connected"
    )

}


function renderHealthVitalsSummary(metrics, history){

    const hasVitals =
    metrics &&
    Number(metrics.days_with_vitals) > 0

    Object.entries(
        healthVitalsMetrics
    ).forEach(
        ([field, config]) => {
            const values =
            history
            .filter(item => hasHealthVitalsMetric(item, field))
            .map(item => Number(item[field]))

            const average =
            values.length > 0
                ? values.reduce((total, value) => total + value, 0) / values.length
                : null

            const trendAverage =
            metrics && Number.isFinite(Number(metrics[config.averageField]))
                ? Number(metrics[config.averageField])
                : null

            const displayedAverage =
            config.zone
                ? average
                : (hasVitals ? trendAverage : null)

            document.getElementById(
                config.summaryValueId
            ).textContent =
            formatHealthVitalsValue(
                displayedAverage,
                config.unit
            )
        }
    )

    document.getElementById(
        "vitalsDaysWithData"
    ).textContent =
    hasVitals
        ? new Intl.NumberFormat().format(
            metrics.days_with_vitals
        )
        : "—"

}


function renderHealthVitalsComparisons(trends, history = []){

    const current =
    trends && trends.current

    const previous =
    trends && trends.previous

    const changes =
    trends && trends.comparison

    Object.entries(
        healthVitalsMetrics
    ).forEach(
        ([field, config]) => {
            const hasMetricData =
            !config.zone ||
            history.some(
                item =>
                hasHealthVitalsMetric(
                    item,
                    field
                )
            )

            setHealthVitalsComparison(
                config,
                current && current[config.averageField],
                previous && previous[config.averageField],
                changes && changes[config.comparisonField],
                current && current.days_with_vitals,
                previous && previous.days_with_vitals,
                hasMetricData
            )
        }
    )

}


function setHealthVitalsComparison(
    config,
    currentValue,
    previousValue,
    changePercent,
    currentDays,
    previousDays,
    hasMetricData
){

    const valueElement =
    document.getElementById(
        config.changeValueId
    )

    const detailElement =
    document.getElementById(
        config.comparisonValueId
    )

    valueElement.classList.remove(
        "positive",
        "negative"
    )

    if(
        Number(currentDays) <= 0 ||
        Number(previousDays) <= 0 ||
        !hasMetricData ||
        !Number.isFinite(Number(currentValue)) ||
        !Number.isFinite(Number(previousValue)) ||
        Number(previousValue) <= 0 ||
        !Number.isFinite(Number(changePercent))
    ){
        valueElement.textContent = "—"
        detailElement.textContent = "No previous-period data"
        return
    }

    const change =
    Number(changePercent)

    let trendClass = ""
    if(config.lowerIsBetter){
        trendClass =
        change < 0
            ? "positive"
            : change > 0
                ? "negative"
                : ""
    }
    else if(!config.zone){
        trendClass =
        change > 0
            ? "positive"
            : change < 0
                ? "negative"
                : ""
    }

    if(trendClass){
        valueElement.classList.add(trendClass)
    }

    const direction =
    change > 0
        ? "↑"
        : change < 0
            ? "↓"
            : "→"

    valueElement.textContent =
    `${direction} ${Math.abs(change).toFixed(1)}%`

    detailElement.textContent =
    `${formatHealthVitalsValue(currentValue, config.unit)} vs ${formatHealthVitalsValue(previousValue, config.unit)} avg`

}


function renderHealthVitalsChart(){

    const chart =
    document.getElementById(
        "vitalsChart"
    )

    const status =
    document.getElementById(
        "vitalsChartStatus"
    )

    const config =
    healthVitalsMetrics[healthVitalsMetric]

    document.getElementById(
        "vitalsChartSubtitle"
    ).textContent =
    `${config.label} by day · select a point to view daily readings`

    chart.replaceChildren()

    if(!healthVitalsTrends){
        status.textContent =
        "Vitals chart could not be loaded."
        return
    }

    const valuesByDate = new Map()
    healthVitalsHistory.forEach(
        item => {
            if(!item.date){
                return
            }

            valuesByDate.set(
                item.date.slice(0, 10),
                hasHealthVitalsMetric(item, healthVitalsMetric)
                    ? Number(item[healthVitalsMetric])
                    : null
            )
        }
    )

    const dates =
    getHealthDatesInRange(
        healthVitalsTrends.from,
        healthVitalsTrends.to
    )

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
        "No vitals data is available for this metric in the selected period."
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
    const left = 64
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
    const tickStep =
    healthVitalsMetric.includes("_zone_")
        ? 5
        : 10
    const axisMaximum =
    Math.ceil(maximum / 3 / tickStep) *
    tickStep * 3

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
        `Daily ${config.label.toLowerCase()} from ${formatHealthChartDate(healthVitalsTrends.from)} to ${formatHealthChartDate(healthVitalsTrends.to)}`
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
        formatHealthVitalsValue(
            tick * axisMaximum / 3,
            config.unit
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
                    point.date === healthVitalsSelectedDate
                        ? "health-chart-point is-selected"
                        : "health-chart-point"
                )
                circle.setAttribute("role", "button")
                circle.setAttribute("tabindex", "0")
                circle.setAttribute(
                    "aria-label",
                    `${formatHealthChartDate(point.date)}: ${formatHealthVitalsValue(point.value, config.unit)}. Select for details.`
                )
                circle.addEventListener(
                    "click",
                    () => loadHealthVitalsDay(point.date)
                )
                circle.addEventListener(
                    "keydown",
                    event => {
                        if(event.key === "Enter" || event.key === " "){
                            event.preventDefault()
                            loadHealthVitalsDay(point.date)
                        }
                    }
                )

                const title =
                document.createElementNS(
                    svgNS,
                    "title"
                )
                title.textContent =
                `${formatHealthChartDate(point.date)}: ${formatHealthVitalsValue(point.value, config.unit)}`
                circle.appendChild(title)
                svg.appendChild(circle)
            }

            const shouldLabel =
            healthVitalsPeriod === "week" ||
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
                healthVitalsPeriod === "week"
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


async function loadHealthVitalsDay(
    date,
    loadVersion = healthVitalsLoadVersion
){

    if(!date){
        return
    }

    healthVitalsSelectedDate = date
    const dayLoadVersion =
    ++healthVitalsDayLoadVersion

    document.getElementById(
        "vitalsSelectedDate"
    ).textContent =
    formatHealthChartDate(date)

    document.getElementById(
        "vitalsSelectedStatus"
    ).textContent =
    "Loading selected-day readings..."

    try{
        const vitals =
        await getDailyVitals(date)

        if(
            loadVersion !== healthVitalsLoadVersion ||
            dayLoadVersion !== healthVitalsDayLoadVersion
        ){
            return
        }

        renderHealthVitalsDay(vitals)
    }
    catch(error){
        if(
            loadVersion !== healthVitalsLoadVersion ||
            dayLoadVersion !== healthVitalsDayLoadVersion
        ){
            return
        }

        console.error(
            `Failed to load vitals for ${date}:`,
            error
        )
        renderHealthVitalsDayUnavailable(
            getHealthVitalsErrorMessage(
                error,
                "Could not load readings for this date."
            )
        )
    }

    renderHealthVitalsChart()

}


function renderHealthVitalsDay(vitals){

    document.getElementById(
        "vitalsSelectedStatus"
    ).textContent = ""

    Object.entries(
        healthVitalsMetrics
    ).forEach(
        ([field, config]) => {
            document.getElementById(
                config.selectedValueId
            ).textContent =
            formatHealthVitalsValue(
                vitals && vitals[field],
                config.unit
            )
        }
    )

}


function renderHealthVitalsDayUnavailable(message){

    document.getElementById(
        "vitalsSelectedStatus"
    ).textContent = message

    Object.values(
        healthVitalsMetrics
    ).forEach(
        config => {
            document.getElementById(
                config.selectedValueId
            ).textContent = "—"
        }
    )

}


function formatHealthVitalsValue(value, unit){

    if(
        value === null ||
        value === undefined ||
        !Number.isFinite(Number(value))
    ){
        return "—"
    }

    const formatted =
    new Intl.NumberFormat(
        undefined,
        {maximumFractionDigits: 1}
    ).format(Number(value))

    return `${formatted} ${unit}`

}


function hasHealthVitalsMetric(vitals, field){

    return vitals &&
        vitals[field] !== null &&
        vitals[field] !== undefined &&
        Number.isFinite(Number(vitals[field]))

}


function updateHealthVitalsPeriodButtons(){

    document
    .querySelectorAll(
        "[data-vitals-period]"
    )
    .forEach(
        button => {
            const active =
            button.dataset.vitalsPeriod ===
            healthVitalsPeriod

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


async function startHealthVitalsConnection(event){

    event.preventDefault()

    const button =
    document.getElementById(
        "healthVitalsConnectButton"
    )

    button.setAttribute(
        "aria-busy",
        "true"
    )

    setHealthVitalsMessage(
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

        setHealthVitalsMessage(
            getHealthVitalsErrorMessage(
                error,
                "Could not start Google Health connection."
            ),
            "error"
        )
    }

}


async function syncHealthVitals(){

    const button =
    document.getElementById(
        "healthVitalsSyncButton"
    )

    button.disabled = true
    button.textContent = "Syncing..."

    setHealthVitalsMessage(
        "Syncing vitals from Google Health..."
    )

    try{
        await syncDailyVitals()
        const refreshed =
        await loadHealthVitals()

        if(!refreshed){
            throw new Error(
                "Vitals synced, but the latest data could not be reloaded."
            )
        }

        button.disabled = true

        setHealthVitalsMessage(
            "Vitals data synced successfully.",
            "success"
        )
    }
    catch(error){
        console.error(
            "Failed to sync vitals:",
            error
        )

        if(error && error.reauthorizationRequired){
            markGoogleHealthReauthorizationRequired()
        }

        setHealthVitalsMessage(
            getHealthVitalsErrorMessage(
                error,
                "Could not sync vitals data."
            ),
            "error"
        )
    }
    finally{
        button.textContent = "↻ Sync vitals"
        button.disabled =
        document.getElementById(
            "healthVitalsConnectedBadge"
        ).hidden
    }

}


function getHealthVitalsErrorMessage(error, fallback){

    return error instanceof Error && error.message
        ? error.message
        : fallback

}


function setHealthVitalsMessage(message, type = ""){

    const element =
    document.getElementById(
        "healthVitalsMessage"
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
