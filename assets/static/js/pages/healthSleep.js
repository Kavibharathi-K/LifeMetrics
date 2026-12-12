let healthSleepPeriod = "week"
let healthSleepMetric = "time_asleep"
let healthSleepHistory = []
let healthSleepTrends = null
let healthSleepSelectedDate = ""
let healthSleepLoadVersion = 0
let healthSleepDayLoadVersion = 0

const healthSleepChartMetrics = {
    time_asleep: {
        label: "Time asleep",
        unit: "hr"
    },
    sleep_period: {
        label: "Main sleep period",
        unit: "hr"
    },
    total_sleep: {
        label: "Total including naps",
        unit: "hr"
    }
}

const healthSleepStages = [
    {key: "DEEP", label: "Deep", className: "deep"},
    {key: "LIGHT", label: "Light", className: "light"},
    {key: "REM", label: "REM", className: "rem"},
    {key: "AWAKE", label: "Awake", className: "awake"}
]


function initializeHealthSleep(){

    const syncButton =
    document.getElementById(
        "healthSleepSyncButton"
    )

    const connectButton =
    document.getElementById(
        "healthSleepConnectButton"
    )

    const metricSelect =
    document.getElementById(
        "sleepChartMetric"
    )

    if(!syncButton || !connectButton || !metricSelect){
        return
    }

    syncButton.addEventListener(
        "click",
        syncHealthSleep
    )

    connectButton.addEventListener(
        "click",
        startHealthSleepConnection
    )

    document
    .querySelectorAll(
        "[data-sleep-period]"
    )
    .forEach(
        button => {
            button.addEventListener(
                "click",
                function(){
                    const period =
                    button.dataset.sleepPeriod

                    if(period !== "week" && period !== "month"){
                        return
                    }

                    healthSleepPeriod = period
                    updateHealthSleepPeriodButtons()
                    loadHealthSleep()
                }
            )
        }
    )

    metricSelect.addEventListener(
        "change",
        function(){
            if(
                !Object.prototype.hasOwnProperty.call(
                    healthSleepChartMetrics,
                    metricSelect.value
                )
            ){
                return
            }

            healthSleepMetric = metricSelect.value
            renderHealthSleepChart()
        }
    )

    loadHealthSleep()

}


async function loadHealthSleep(){

    const loadVersion =
    ++healthSleepLoadVersion

    document.getElementById(
        "sleepChartStatus"
    ).textContent =
    "Loading sleep history..."

    setHealthSleepMessage("")

    const [connectionResult, trendsResult] =
    await Promise.allSettled([
        getGoogleHealthConnection(),
        getSleepTrends(healthSleepPeriod)
    ])

    if(loadVersion !== healthSleepLoadVersion){
        return false
    }

    if(connectionResult.status === "fulfilled"){
        renderHealthSleepConnection(
            connectionResult.value
        )
    }
    else{
        console.error(
            "Failed to load Google Health connection status:",
            connectionResult.reason
        )
        renderHealthSleepConnectionError()
    }

    if(trendsResult.status === "rejected"){
        console.error(
            "Failed to load sleep trends:",
            trendsResult.reason
        )
        healthSleepHistory = []
        healthSleepTrends = null
        renderHealthSleepSummary(null)
        renderHealthSleepComparisons(null)
        renderHealthSleepChart()
        renderHealthSleepDayUnavailable(
            "Sleep period could not be loaded."
        )
        setHealthSleepMessage(
            getHealthSleepErrorMessage(
                trendsResult.reason,
                "Could not load sleep trends."
            ),
            "error"
        )
        return false
    }

    healthSleepTrends =
    trendsResult.value

    document.getElementById(
        "sleepDateRange"
    ).textContent =
    `${formatHealthSleepDate(healthSleepTrends.from)} – ${formatHealthSleepDate(healthSleepTrends.to)}`

    document.getElementById(
        "sleepComparisonSubtitle"
    ).textContent =
    healthSleepPeriod === "week"
        ? "This week to date compared with the previous full week."
        : "Last 30 days compared with the previous 30 days."

    renderHealthSleepSummary(
        healthSleepTrends.current
    )

    renderHealthSleepComparisons(
        healthSleepTrends
    )

    let history
    try{
        history = await getSleepHistory(
            healthSleepTrends.from,
            healthSleepTrends.to
        )
    }
    catch(error){
        if(loadVersion !== healthSleepLoadVersion){
            return false
        }

        console.error(
            "Failed to load sleep history:",
            error
        )
        healthSleepHistory = []
        renderHealthSleepChart()
        renderHealthSleepDayUnavailable(
            "Daily sleep history could not be loaded."
        )
        setHealthSleepMessage(
            getHealthSleepErrorMessage(
                error,
                "Could not load daily sleep history."
            ),
            "error"
        )
        return false
    }

    if(loadVersion !== healthSleepLoadVersion){
        return false
    }

    healthSleepHistory =
    Array.isArray(history)
        ? history
        : []

    renderHealthSleepChart()

    const datesWithSleep =
    Array.from(
        new Set(
            healthSleepHistory
            .map(
                session =>
                getHealthSleepSessionDate(session)
            )
            .filter(Boolean)
        )
    ).sort()

    if(datesWithSleep.length === 0){
        healthSleepSelectedDate = ""
        renderHealthSleepDayUnavailable(
            "No sleep data is available for this period yet."
        )
        return true
    }

    const selectedDate =
    datesWithSleep.includes(healthSleepSelectedDate)
        ? healthSleepSelectedDate
        : datesWithSleep[datesWithSleep.length - 1]

    await loadHealthSleepDay(
        selectedDate,
        loadVersion
    )

    return true

}


function renderHealthSleepConnection(connection){

    if(isGoogleHealthReauthorizationRequired(connection)){
        markGoogleHealthReauthorizationRequired()
        return
    }

    const connected =
    Boolean(connection && connection.connected)

    document.getElementById(
        "healthSleepConnectionTitle"
    ).textContent =
    connected
        ? "Google Health connected"
        : "Connect Google Health"

    document.getElementById(
        "healthSleepConnectionDescription"
    ).textContent =
    connected
        ? "Your synced sleep data is shown below."
        : "Connect your account to sync sleep data."

    document.getElementById(
        "healthSleepConnectButton"
    ).hidden = connected

    document.getElementById(
        "healthSleepConnectedBadge"
    ).hidden = !connected

    document.getElementById(
        "healthSleepSyncButton"
    ).disabled = !connected

    document.getElementById(
        "healthSleepConnectionCard"
    ).classList.toggle(
        "is-connected",
        connected
    )

}


function renderHealthSleepConnectionError(){

    document.getElementById(
        "healthSleepConnectionTitle"
    ).textContent =
    "Google Health connection status unavailable"

    document.getElementById(
        "healthSleepConnectionDescription"
    ).textContent =
    "Could not check the connection. Please retry."

    document.getElementById(
        "healthSleepConnectButton"
    ).hidden = true

    document.getElementById(
        "healthSleepConnectedBadge"
    ).hidden = true

    document.getElementById(
        "healthSleepSyncButton"
    ).disabled = true

    document.getElementById(
        "healthSleepConnectionCard"
    ).classList.remove(
        "is-connected"
    )

}


function renderHealthSleepSummary(metrics){

    const hasSleep =
    metrics &&
    Number(metrics.days_with_sleep) > 0

    setHealthSleepSummaryValue(
        "sleepAverageAsleep",
        hasSleep
            ? metrics.average_time_asleep_minutes
            : null
    )

    setHealthSleepSummaryValue(
        "sleepAveragePeriod",
        hasSleep
            ? metrics.average_sleep_duration_minutes
            : null
    )

    setHealthSleepSummaryValue(
        "sleepAverageDeep",
        hasSleep
            ? metrics.average_deep_sleep_minutes
            : null
    )

    setHealthSleepSummaryValue(
        "sleepAverageLight",
        hasSleep
            ? metrics.average_light_sleep_minutes
            : null
    )

    setHealthSleepSummaryValue(
        "sleepAverageREM",
        hasSleep
            ? metrics.average_rem_sleep_minutes
            : null
    )

    setHealthSleepSummaryValue(
        "sleepAverageAwake",
        hasSleep
            ? metrics.average_awake_minutes
            : null
    )

    setHealthSleepSummaryValue(
        "sleepAverageNap",
        hasSleep
            ? metrics.average_nap_duration_minutes
            : null
    )

    document.getElementById(
        "sleepDaysWithSleep"
    ).textContent =
    hasSleep
        ? new Intl.NumberFormat().format(
            metrics.days_with_sleep
        )
        : "—"

    document.getElementById(
        "sleepAverageBedtime"
    ).textContent =
    hasSleep
        ? formatHealthSleepTimeOfDay(metrics.average_bedtime)
        : "—"

    document.getElementById(
        "sleepAverageWakeTime"
    ).textContent =
    hasSleep
        ? formatHealthSleepTimeOfDay(metrics.average_wake_time)
        : "—"

    document.getElementById(
        "sleepAverageTotal"
    ).textContent =
    hasSleep
        ? formatHealthSleepDuration(
            metrics.average_total_sleep_minutes
        )
        : "—"

}


function setHealthSleepSummaryValue(
    elementId,
    minutes
){

    document.getElementById(
        elementId
    ).textContent =
    minutes === null ||
    minutes === undefined ||
    !Number.isFinite(Number(minutes))
        ? "—"
        : formatHealthSleepDuration(minutes)

}


function renderHealthSleepComparisons(trends){

    const current =
    trends && trends.current

    const previous =
    trends && trends.previous

    const comparison =
    trends && trends.comparison

    setHealthSleepComparison(
        "sleepPeriodChange",
        "sleepPeriodComparison",
        current && current.average_sleep_duration_minutes,
        previous && previous.average_sleep_duration_minutes,
        comparison && comparison.sleep_duration_change_percent
    )

    setHealthSleepComparison(
        "sleepAsleepChange",
        "sleepAsleepComparison",
        current && current.average_time_asleep_minutes,
        previous && previous.average_time_asleep_minutes,
        comparison && comparison.time_asleep_change_percent
    )

    setHealthSleepComparison(
        "sleepDeepChange",
        "sleepDeepComparison",
        current && current.average_deep_sleep_minutes,
        previous && previous.average_deep_sleep_minutes,
        comparison && comparison.deep_sleep_change_percent
    )

    setHealthSleepComparison(
        "sleepLightChange",
        "sleepLightComparison",
        current && current.average_light_sleep_minutes,
        previous && previous.average_light_sleep_minutes,
        comparison && comparison.light_sleep_change_percent
    )

    setHealthSleepComparison(
        "sleepREMChange",
        "sleepREMComparison",
        current && current.average_rem_sleep_minutes,
        previous && previous.average_rem_sleep_minutes,
        comparison && comparison.rem_sleep_change_percent
    )

    setHealthSleepComparison(
        "sleepTotalChange",
        "sleepTotalComparison",
        current && current.average_total_sleep_minutes,
        previous && previous.average_total_sleep_minutes,
        comparison && comparison.total_sleep_change_percent
    )

}


function setHealthSleepComparison(
    valueElementId,
    detailElementId,
    currentValue,
    previousValue,
    changePercent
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
        Number(previousValue) <= 0 ||
        !Number.isFinite(Number(changePercent))
    ){
        valueElement.textContent = "—"
        detailElement.textContent = "No previous-period data"
        return
    }

    const change =
    Number(changePercent)

    if(change > 0){
        valueElement.classList.add("positive")
    }
    else if(change < 0){
        valueElement.classList.add("negative")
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
    `${formatHealthSleepDuration(currentValue)} vs ${formatHealthSleepDuration(previousValue)} avg`

}


function renderHealthSleepChart(){

    const chart =
    document.getElementById(
        "sleepChart"
    )

    const status =
    document.getElementById(
        "sleepChartStatus"
    )

    const config =
    healthSleepChartMetrics[healthSleepMetric]

    document.getElementById(
        "sleepChartSubtitle"
    ).textContent =
    `${config.label} by day · select a point to view stage details`

    chart.replaceChildren()

    const dailyData =
    groupHealthSleepHistory(healthSleepHistory)

    if(!healthSleepTrends){
        status.textContent =
        "Sleep chart could not be loaded."
        return
    }

    const dates =
    getHealthSleepDatesInRange(
        healthSleepTrends.from,
        healthSleepTrends.to
    )

    const values =
    dates.map(
        date => ({
            date,
            value:
            dailyData.has(date)
                ? dailyData.get(date)[healthSleepMetric]
                : null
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
        "No sleep data is available for this period yet."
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
        60
    )

    const tickMinutes =
    Math.max(
        30,
        Math.ceil(maximum / 3 / 30) * 30
    )

    const axisMaximum =
    tickMinutes * 3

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
        `Daily ${config.label.toLowerCase()} from ${formatHealthSleepDate(healthSleepTrends.from)} to ${formatHealthSleepDate(healthSleepTrends.to)}`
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
        formatHealthSleepDuration(
            tick * tickMinutes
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
                    point.date === healthSleepSelectedDate
                        ? "health-chart-point is-selected"
                        : "health-chart-point"
                )
                circle.setAttribute("role", "button")
                circle.setAttribute("tabindex", "0")
                circle.setAttribute(
                    "aria-label",
                    `${formatHealthSleepDate(point.date)}: ${formatHealthSleepDuration(point.value)}. Select for sleep details.`
                )
                circle.addEventListener(
                    "click",
                    () => loadHealthSleepDay(point.date)
                )
                circle.addEventListener(
                    "keydown",
                    event => {
                        if(event.key === "Enter" || event.key === " "){
                            event.preventDefault()
                            loadHealthSleepDay(point.date)
                        }
                    }
                )

                const title =
                document.createElementNS(
                    svgNS,
                    "title"
                )
                title.textContent =
                `${formatHealthSleepDate(point.date)}: ${formatHealthSleepDuration(point.value)}`
                circle.appendChild(title)
                svg.appendChild(circle)
            }

            const shouldLabel =
            healthSleepPeriod === "week" ||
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
                healthSleepPeriod === "week"
                    ? new Intl.DateTimeFormat(
                        undefined,
                        {weekday: "short", timeZone: "UTC"}
                    ).format(
                        new Date(`${point.date}T00:00:00Z`)
                    )
                    : formatHealthSleepDate(point.date)
                svg.appendChild(label)
            }
        }
    )

    chart.appendChild(svg)

}


function groupHealthSleepHistory(history){

    const daily = new Map()

    history.forEach(
        session => {
            const date =
            getHealthSleepSessionDate(session)

            if(!date){
                return
            }

            if(!daily.has(date)){
                daily.set(
                    date,
                    {
                        time_asleep: 0,
                        sleep_period: 0,
                        nap_asleep: 0,
                        hasMainSleep: false,
                        hasNap: false
                    }
                )
            }

            const record =
            daily.get(date)

            if(session.is_nap){
                record.nap_asleep +=
                getHealthSleepSessionAsleep(session)
                record.hasNap = true
                return
            }

            if(session.is_main_sleep){
                record.time_asleep +=
                Number(session.minutes_asleep) || 0

                record.sleep_period +=
                Number(session.duration_minutes) || 0

                record.hasMainSleep = true
            }
        }
    )

    daily.forEach(
        record => {
            record.total_sleep =
            record.time_asleep +
            record.nap_asleep

            if(!record.hasMainSleep){
                record.time_asleep = null
                record.sleep_period = null
            }
            if(!record.hasMainSleep && !record.hasNap){
                record.total_sleep = null
            }
        }
    )

    return daily

}


async function loadHealthSleepDay(
    date,
    loadVersion = healthSleepLoadVersion
){

    if(!date){
        return
    }

    healthSleepSelectedDate = date

    const dayLoadVersion =
    ++healthSleepDayLoadVersion

    document.getElementById(
        "sleepSelectedDate"
    ).textContent =
    formatHealthSleepDate(date)

    document.getElementById(
        "sleepSelectedStatus"
    ).textContent =
    "Loading sleep stages..."

    try{
        const sessions =
        await getDailySleep(date)

        if(
            loadVersion !== healthSleepLoadVersion ||
            dayLoadVersion !== healthSleepDayLoadVersion
        ){
            return
        }

        renderHealthSleepDay(sessions)
    }
    catch(error){
        if(
            loadVersion !== healthSleepLoadVersion ||
            dayLoadVersion !== healthSleepDayLoadVersion
        ){
            return
        }

        console.error(
            `Failed to load sleep for ${date}:`,
            error
        )
        renderHealthSleepDayUnavailable(
            getHealthSleepErrorMessage(
                error,
                "Could not load sleep details for this date."
            )
        )
    }

    renderHealthSleepChart()

}


function renderHealthSleepDay(sessions){

    const daySessions =
    Array.isArray(sessions)
        ? sessions
        : []

    const mainSessions =
    daySessions.filter(
        session =>
        session.is_main_sleep
    )

    const napSessions =
    daySessions.filter(
        session =>
        session.is_nap
    )

    const status =
    document.getElementById(
        "sleepSelectedStatus"
    )

    const stageTimeline =
    document.getElementById(
        "sleepSelectedStageTimeline"
    )

    const stageLegend =
    document.getElementById(
        "sleepSelectedStageLegend"
    )

    stageTimeline.replaceChildren()
    stageLegend.replaceChildren()

    if(mainSessions.length === 0){
        status.textContent =
        napSessions.length > 0
            ? "No main sleep recorded; nap details are shown below."
            : "No sleep data is available for this date."
    }
    else{
        status.textContent = ""
    }

    const timeAsleep =
    sumSleepValue(
        mainSessions,
        session => session.minutes_asleep
    )

    const sleepPeriod =
    sumSleepValue(
        mainSessions,
        session => session.duration_minutes
    )

    const inSleepPeriod =
    sumSleepValue(
        mainSessions,
        session => session.minutes_in_sleep_period
    )

    setHealthSleepDetail(
        "sleepSelectedAsleep",
        mainSessions.length > 0
            ? formatHealthSleepDuration(timeAsleep)
            : "—"
    )

    setHealthSleepDetail(
        "sleepSelectedPeriod",
        mainSessions.length > 0
            ? formatHealthSleepDuration(sleepPeriod)
            : "—"
    )

    setHealthSleepDetail(
        "sleepSelectedInSleepPeriod",
        mainSessions.length > 0
            ? formatHealthSleepDuration(inSleepPeriod)
            : "—"
    )

    const bedtime =
    getHealthSleepBoundaryTime(
        mainSessions,
        "start_time",
        false
    )

    const wakeTime =
    getHealthSleepBoundaryTime(
        mainSessions,
        "end_time",
        true
    )

    setHealthSleepDetail(
        "sleepSelectedBedtime",
        bedtime
            ? formatHealthSleepClockTime(bedtime)
            : "—"
    )

    setHealthSleepDetail(
        "sleepSelectedWakeTime",
        wakeTime
            ? formatHealthSleepClockTime(wakeTime)
            : "—"
    )

    const latency =
    sumSleepValue(
        mainSessions,
        session => session.minutes_to_fall_asleep
    )

    const awake =
    sumSleepValue(
        mainSessions,
        session => session.minutes_awake
    )

    const afterWake =
    sumSleepValue(
        mainSessions,
        session => session.minutes_after_wake_up
    )

    setHealthSleepDetail(
        "sleepSelectedLatency",
        mainSessions.length > 0
            ? formatHealthSleepDuration(latency)
            : "—"
    )

    setHealthSleepDetail(
        "sleepSelectedAwake",
        mainSessions.length > 0
            ? formatHealthSleepDuration(awake)
            : "—"
    )

    setHealthSleepDetail(
        "sleepSelectedAfterWake",
        mainSessions.length > 0
            ? formatHealthSleepDuration(afterWake)
            : "—"
    )

    const stages =
    mainSessions.flatMap(
        session =>
        Array.isArray(session.stages)
            ? session.stages
            : []
    )

    renderHealthSleepStageTimeline(
        stages,
        stageTimeline,
        stageLegend
    )

    const napMinutes =
    sumSleepValue(
        napSessions,
        getHealthSleepSessionAsleep
    )

    document.getElementById(
        "sleepSelectedNaps"
    ).textContent =
    napSessions.length > 0
        ? `${napSessions.length} ${napSessions.length === 1 ? "nap" : "naps"} · ${formatHealthSleepDuration(napMinutes)} total`
        : "No naps recorded for this date."

}


function renderHealthSleepStageTimeline(
    stages,
    timeline,
    legend
){

    timeline.classList.remove("is-unavailable")

    const totals = {
        DEEP: 0,
        LIGHT: 0,
        REM: 0,
        AWAKE: 0
    }

    const normalizedStages =
    stages
    .map(
        stage => {
            const type =
            normalizeHealthSleepStage(stage.stage)

            if(
                Object.prototype.hasOwnProperty.call(
                    totals,
                    type
                )
            ){
                const duration =
                Number(stage.duration_minutes)

                if(Number.isFinite(duration) && duration > 0){
                    totals[type] += duration
                }
            }

            return {
                ...stage,
                type
            }
        }
    )
    .filter(
        stage =>
        Object.prototype.hasOwnProperty.call(
            totals,
            stage.type
        ) &&
        Number(stage.duration_minutes) > 0
    )
    .sort(
        (left, right) =>
        new Date(left.start_time) -
        new Date(right.start_time)
    )

    const totalMinutes =
    normalizedStages.reduce(
        (total, stage) =>
        total + Number(stage.duration_minutes),
        0
    )

    if(totalMinutes > 0){
        normalizedStages.forEach(
            stage => {
                const segment =
                document.createElement("span")

                segment.className =
                `health-sleep-stage-segment health-sleep-stage-${getHealthSleepStageClass(stage.type)}`

                segment.style.width =
                `${Number(stage.duration_minutes) / totalMinutes * 100}%`

                segment.setAttribute("aria-hidden", "true")
                segment.title =
                `${getHealthSleepStageLabel(stage.type)} · ${formatHealthSleepDuration(stage.duration_minutes)}`

                timeline.appendChild(segment)
            }
        )

        timeline.setAttribute(
            "aria-label",
            normalizedStages
            .map(
                stage =>
                `${getHealthSleepStageLabel(stage.type)} ${formatHealthSleepDuration(stage.duration_minutes)}`
            )
            .join(", ")
        )
    }
    else{
        timeline.classList.add(
            "is-unavailable"
        )
        timeline.setAttribute(
            "aria-label",
            "Sleep stage timeline unavailable"
        )
    }

    healthSleepStages.forEach(
        stage => {
            const item =
            document.createElement("li")

            const dot =
            document.createElement("span")
            dot.className =
            `health-sleep-stage-dot health-sleep-stage-${stage.className}`

            const label =
            document.createElement("span")
            label.textContent = stage.label

            const value =
            document.createElement("strong")
            const minutes =
            totals[stage.key]

            value.textContent =
            minutes > 0
                ? formatHealthSleepDuration(minutes)
                : "—"

            item.append(dot, label, value)
            legend.appendChild(item)
        }
    )

    if(totalMinutes <= 0){
        document.getElementById(
            "sleepSelectedStatus"
        ).textContent =
        "Sleep stage details are not available for this night."
    }

}


function renderHealthSleepDayUnavailable(message){

    document.getElementById(
        "sleepSelectedStatus"
    ).textContent = message

    document.getElementById(
        "sleepSelectedStageTimeline"
    ).replaceChildren()

    document.getElementById(
        "sleepSelectedStageTimeline"
    ).classList.add("is-unavailable")

    document.getElementById(
        "sleepSelectedStageLegend"
    ).replaceChildren()

    [
        "sleepSelectedAsleep",
        "sleepSelectedPeriod",
        "sleepSelectedInSleepPeriod",
        "sleepSelectedBedtime",
        "sleepSelectedWakeTime",
        "sleepSelectedLatency",
        "sleepSelectedAwake",
        "sleepSelectedAfterWake"
    ].forEach(
        elementId => {
            setHealthSleepDetail(
                elementId,
                "—"
            )
        }
    )

    document.getElementById(
        "sleepSelectedNaps"
    ).textContent = ""

}


function setHealthSleepDetail(
    elementId,
    value
){

    document.getElementById(
        elementId
    ).textContent = value

}


function sumSleepValue(
    sessions,
    valueGetter
){

    return sessions.reduce(
        (total, session) => {
            const value =
            Number(valueGetter(session))

            return total +
                (Number.isFinite(value) ? value : 0)
        },
        0
    )

}


function getHealthSleepSessionAsleep(session){

    const minutesAsleep =
    Number(session.minutes_asleep)

    if(
        session.minutes_asleep !== null &&
        session.minutes_asleep !== undefined &&
        Number.isFinite(minutesAsleep)
    ){
        return Math.max(0, minutesAsleep)
    }

    const duration =
    Number(session.duration_minutes)

    return Number.isFinite(duration)
        ? duration
        : 0

}


function getHealthSleepBoundaryTime(
    sessions,
    field,
    latest
){

    const times =
    sessions
    .map(
        session =>
        new Date(session[field])
    )
    .filter(
        date =>
        Number.isFinite(date.getTime())
    )
    .sort(
        (left, right) =>
        left.getTime() - right.getTime()
    )

    if(times.length === 0){
        return null
    }

    return latest
        ? times[times.length - 1]
        : times[0]

}


function normalizeHealthSleepStage(stage){

    return String(stage || "")
    .toUpperCase()
    .replace(/^SLEEP_STAGE_TYPE_/, "")

}


function getHealthSleepStageClass(stage){

    const definition =
    healthSleepStages.find(
        item =>
        item.key === stage
    )

    return definition
        ? definition.className
        : "awake"

}


function getHealthSleepStageLabel(stage){

    const definition =
    healthSleepStages.find(
        item =>
        item.key === stage
    )

    return definition
        ? definition.label
        : "Sleep"

}


function getHealthSleepSessionDate(session){

    if(!session || !session.start_time){
        return ""
    }

    const startTime =
    new Date(session.start_time)

    if(!Number.isFinite(startTime.getTime())){
        return ""
    }

    const parts =
    new Intl.DateTimeFormat(
        "en-US",
        {
            timeZone: "Asia/Kolkata",
            year: "numeric",
            month: "2-digit",
            day: "2-digit"
        }
    ).formatToParts(startTime)

    const values = {}
    parts.forEach(
        part => {
            values[part.type] = part.value
        }
    )

    return `${values.year}-${values.month}-${values.day}`

}


function getHealthSleepDatesInRange(
    from,
    to
){

    const dates = []

    for(
        let date = from;
        date <= to;
        date = addHealthSleepDays(date)
    ){
        dates.push(date)
    }

    return dates

}


function addHealthSleepDays(date){

    const nextDate =
    new Date(`${date}T00:00:00Z`)

    nextDate.setUTCDate(
        nextDate.getUTCDate() + 1
    )

    return [
        nextDate.getUTCFullYear(),
        String(nextDate.getUTCMonth() + 1).padStart(2, "0"),
        String(nextDate.getUTCDate()).padStart(2, "0")
    ].join("-")

}


function formatHealthSleepDuration(minutes){

    const totalMinutes =
    Math.max(
        0,
        Math.round(Number(minutes) || 0)
    )

    const hours =
    Math.floor(totalMinutes / 60)

    const remainingMinutes =
    totalMinutes % 60

    if(hours === 0){
        return `${remainingMinutes}m`
    }

    return `${hours}h ${remainingMinutes}m`

}


function formatHealthSleepTimeOfDay(value){

    if(!value){
        return "—"
    }

    const match =
    String(value).match(/^(\d{2}):(\d{2})/)

    if(!match){
        return value
    }

    const date =
    new Date(
        `2000-01-01T${match[1]}:${match[2]}:00Z`
    )

    return new Intl.DateTimeFormat(
        undefined,
        {
            hour: "numeric",
            minute: "2-digit",
            timeZone: "UTC"
        }
    ).format(date)

}


function formatHealthSleepClockTime(date){

    return new Intl.DateTimeFormat(
        undefined,
        {
            hour: "numeric",
            minute: "2-digit",
            timeZone: "Asia/Kolkata"
        }
    ).format(date)

}


function formatHealthSleepDate(date){

    return new Intl.DateTimeFormat(
        undefined,
        {
            month: "short",
            day: "numeric",
            timeZone: "UTC"
        }
    ).format(
        new Date(`${date}T00:00:00Z`)
    )

}


function updateHealthSleepPeriodButtons(){

    document
    .querySelectorAll(
        "[data-sleep-period]"
    )
    .forEach(
        button => {
            const active =
            button.dataset.sleepPeriod ===
            healthSleepPeriod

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


async function startHealthSleepConnection(event){

    event.preventDefault()

    const button =
    document.getElementById(
        "healthSleepConnectButton"
    )

    button.setAttribute(
        "aria-busy",
        "true"
    )

    setHealthSleepMessage(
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

        setHealthSleepMessage(
            getHealthSleepErrorMessage(
                error,
                "Could not start Google Health connection."
            ),
            "error"
        )
    }

}


async function syncHealthSleep(){

    const button =
    document.getElementById(
        "healthSleepSyncButton"
    )

    button.disabled = true
    button.textContent = "Syncing..."

    setHealthSleepMessage(
        "Syncing sleep data from Google Health..."
    )

    try{
        await syncSleep()

        const refreshed =
        await loadHealthSleep()

        if(!refreshed){
            throw new Error(
                "Sleep synced, but the latest data could not be reloaded."
            )
        }

        button.disabled = true

        setHealthSleepMessage(
            "Sleep data synced successfully.",
            "success"
        )
    }
    catch(error){
        console.error(
            "Failed to sync sleep:",
            error
        )

        if(error && error.reauthorizationRequired){
            markGoogleHealthReauthorizationRequired()
        }

        setHealthSleepMessage(
            getHealthSleepErrorMessage(
                error,
                "Could not sync sleep data."
            ),
            "error"
        )
    }
    finally{
        button.textContent = "↻ Sync sleep"
        button.disabled =
        document.getElementById(
            "healthSleepConnectedBadge"
        ).hidden
    }

}


function getHealthSleepErrorMessage(
    error,
    fallback
){

    return error instanceof Error && error.message
        ? error.message
        : fallback

}


function setHealthSleepMessage(
    message,
    type = ""
){

    const element =
    document.getElementById(
        "healthSleepMessage"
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
