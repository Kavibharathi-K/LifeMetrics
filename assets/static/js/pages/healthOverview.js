let healthOverviewPeriod = "week"
let healthOverviewSelectedDate = ""
let healthOverviewLoadVersion = 0
let healthConnectionReady = null
let healthAutoSyncSettingsLoaded = false
let healthAutoSyncConnectionExists = false


function initializeHealthOverview(){

    if(
        new URLSearchParams(location.search)
        .get("google_health") === "connected"
    ){
        clearGoogleHealthReauthorizationRequired()
        history.replaceState(
            null,
            "",
            location.pathname
        )
    }

    const syncButton =
    document.getElementById(
        "healthSyncButton"
    )

    const connectButton =
    document.getElementById(
        "healthConnectButton"
    )

    const previousDayButton =
    document.getElementById(
        "healthPreviousDayButton"
    )

    const nextDayButton =
    document.getElementById(
        "healthNextDayButton"
    )

    if(
        !syncButton ||
        !connectButton ||
        !previousDayButton ||
        !nextDayButton
    ){
        return
    }

    syncButton.addEventListener(
        "click",
        syncHealthOverview
    )

    connectButton.addEventListener(
        "click",
        startHealthConnection
    )

    initializeHealthAutoSync()

    previousDayButton.addEventListener(
        "click",
        function(){
            changeHealthOverviewDate(-1)
        }
    )

    nextDayButton.addEventListener(
        "click",
        function(){
            changeHealthOverviewDate(1)
        }
    )

    document
    .querySelectorAll(
        "[data-health-period]"
    )
    .forEach(button => {
        button.addEventListener(
            "click",
            function(){
                const period =
                button.dataset.healthPeriod

                if(period !== "week" && period !== "month"){
                    return
                }

                healthOverviewPeriod = period
                updateHealthPeriodButtons()
                loadHealthOverview()
            }
        )
    })

    loadHealthOverview()

}


function initializeHealthAutoSync(){

    const toggle =
    document.getElementById(
        "healthAutoSyncEnabled"
    )

    if(!toggle){
        return
    }

    toggle.disabled = true
    toggle.addEventListener(
        "change",
        async function(){

            const requestedValue =
            toggle.checked

            toggle.disabled = true

            try{

                const settings =
                await setHealthAutoSyncEnabled(
                    requestedValue
                )

                toggle.checked =
                settings.enabled
                healthAutoSyncConnectionExists =
                settings.connected
                healthAutoSyncSettingsLoaded = true
                updateHealthAutoSyncAvailability()

            }
            catch(error){

                toggle.checked =
                !requestedValue

                if(error.status === 409){
                    healthConnectionReady = false
                }
                updateHealthAutoSyncAvailability()

                setHealthOverviewMessage(
                    error.message ||
                    "Unable to update automatic health sync.",
                    "error"
                )

            }

        }
    )

    loadHealthAutoSyncSettings()

}


async function loadHealthAutoSyncSettings(){

    try{

        const settings =
        await getHealthAutoSyncSettings()

        const toggle =
        document.getElementById(
            "healthAutoSyncEnabled"
        )

        toggle.checked =
        settings.enabled
        healthAutoSyncConnectionExists =
        settings.connected
        healthAutoSyncSettingsLoaded = true
        updateHealthAutoSyncAvailability()

    }
    catch(error){

        document.getElementById(
            "healthAutoSyncEnabled"
        ).disabled = true

        setHealthOverviewMessage(
            error.message ||
            "Unable to load automatic health sync settings.",
            "error"
        )

    }

}


function updateHealthAutoSyncAvailability(){

    const toggle =
    document.getElementById(
        "healthAutoSyncEnabled"
    )

    if(!toggle){
        return
    }

    const control =
    document.getElementById(
        "healthAutoSyncControl"
    )

    if(!control){
        toggle.disabled = true
        return
    }

    const available =
    healthAutoSyncSettingsLoaded &&
    healthAutoSyncConnectionExists &&
    healthConnectionReady !== false

    control.hidden = !available
    toggle.disabled =
    !available

}


function changeHealthOverviewDate(dayOffset){

    const today =
    getHealthTodayDate()

    const nextDate =
    addHealthDays(
        healthOverviewSelectedDate || today,
        dayOffset
    )

    if(nextDate > today){
        return
    }

    healthOverviewSelectedDate = nextDate
    loadHealthOverview()

}


function updateHealthOverviewDate(
    selectedDate,
    today,
    sleepDate
){

    const dateElement =
    document.getElementById(
        "healthSelectedDate"
    )

    dateElement.dateTime = selectedDate
    dateElement.textContent =
    selectedDate === today
        ? "Today"
        : formatHealthOverviewDate(selectedDate)

    const nextDayButton =
    document.getElementById(
        "healthNextDayButton"
    )

    nextDayButton.disabled =
    selectedDate >= today

    const overviewSubtitle =
    document.getElementById(
        "healthOverviewSubtitle"
    )

    overviewSubtitle.textContent =
    selectedDate === today
        ? "A snapshot of today's activity, last night's sleep, and your latest vitals."
        : `Health details for ${formatHealthOverviewDate(selectedDate)}. Sleep is from the preceding night.`

    document.getElementById(
        "healthSleepCardDateLabel"
    ).textContent =
    `Sleep from the night of ${formatHealthOverviewDate(sleepDate)}`

}


function formatHealthOverviewDate(date){

    return new Intl.DateTimeFormat(
        undefined,
        {
            weekday: "short",
            month: "short",
            day: "numeric",
            year: "numeric",
            timeZone: "UTC"
        }
    ).format(
        new Date(`${date}T00:00:00Z`)
    )

}


function resetHealthOverviewData(){

    [
        "healthStepsValue",
        "healthEnergyValue",
        "healthHeartRateValue",
        "healthHRVValue",
        "healthSleepValue",
        "healthSleepCardDuration"
    ].forEach(
        elementId => {
            document.getElementById(
                elementId
            ).textContent = "—"
        }
    )

    renderHealthVitals(null)

    document.getElementById(
        "healthSleepStagesBar"
    ).replaceChildren()

    document.getElementById(
        "healthSleepStageLegend"
    ).replaceChildren()

    document.getElementById(
        "healthSleepStagesStatus"
    ).textContent =
    "Loading sleep stages..."

    document.getElementById(
        "healthSleepBedtime"
    ).textContent = "—"

    document.getElementById(
        "healthSleepWakeTime"
    ).textContent = "—"

    document.getElementById(
        "healthActivityAverage"
    ).textContent = "—"

    document.getElementById(
        "healthActivityComparison"
    ).textContent = "—"

    document.getElementById(
        "healthStepsChart"
    ).replaceChildren()

    document.getElementById(
        "healthStepsChartStatus"
    ).textContent =
    "Loading step history..."

}


async function loadHealthOverview(){

    const loadVersion =
    ++healthOverviewLoadVersion

    const today =
    getHealthTodayDate()

    if(!healthOverviewSelectedDate){
        healthOverviewSelectedDate = today
    }

    if(healthOverviewSelectedDate > today){
        healthOverviewSelectedDate = today
    }

    const selectedDate =
    healthOverviewSelectedDate

    const sleepDate =
    addHealthDays(selectedDate, -1)

    updateHealthOverviewDate(
        selectedDate,
        today,
        sleepDate
    )
    resetHealthOverviewData()

    const period =
    getHealthActivityRange(
        healthOverviewPeriod,
        selectedDate
    )

    const previousPeriod =
    getHealthPreviousActivityRange(
        period,
        healthOverviewPeriod
    )

    const results =
    await Promise.allSettled([
        getGoogleHealthConnection(),
        getActivityHistory(
            period.from,
            period.to
        ),
        getActivityHistory(
            previousPeriod.from,
            previousPeriod.to
        ),
        getVitalsHistory(
            selectedDate,
            selectedDate
        ),
        getDailySleep(sleepDate)
    ])

    if(loadVersion !== healthOverviewLoadVersion){
        return
    }

    const names = [
        "connection status",
        "activity",
        "previous activity",
        "vitals",
        "sleep"
    ]

    const failures = []

    results.forEach(
        (result, index) => {
            if(result.status !== "rejected"){
                return
            }

            console.error(
                `Failed to load health ${names[index]}:`,
                result.reason
            )

            const detail =
            result.reason instanceof Error
                ? result.reason.message
                : "Request failed"

            failures.push(
                `${names[index]}: ${detail}`
            )
        }
    )

    const connectionResult = results[0]
    if(connectionResult.status === "fulfilled"){
        renderHealthConnection(
            connectionResult.value
        )
    }
    else{
        renderHealthConnectionError()
    }

    const activityResult = results[1]
    const previousActivityResult = results[2]
    const vitalsResult = results[3]
    const sleepResult = results[4]

    if(activityResult.status === "fulfilled"){

        const activityHistory =
        activityResult.value

        const selectedActivity =
        activityHistory.find(
            item =>
            item.date &&
            item.date.slice(0, 10) === selectedDate
        )

        renderHealthMetrics(
            selectedActivity,
            vitalsResult.status === "fulfilled"
                ? vitalsResult.value[0]
                : null,
            sleepResult.status === "fulfilled"
                ? sleepResult.value
                : [],
            sleepDate
        )

        renderHealthActivityChart(
            activityHistory,
            previousActivityResult.status === "fulfilled"
                ? previousActivityResult.value
                : [],
            period,
            healthOverviewPeriod
        )

    }
    else{

        renderHealthMetrics(
            null,
            vitalsResult.status === "fulfilled"
                ? vitalsResult.value[0]
                : null,
            sleepResult.status === "fulfilled"
                ? sleepResult.value
                : [],
            sleepDate
        )

        renderHealthActivityChart(
            [],
            previousActivityResult.status === "fulfilled"
                ? previousActivityResult.value
                : [],
            period,
            healthOverviewPeriod
        )

        document.getElementById(
            "healthStepsChartStatus"
        ).textContent =
        "Step history could not be loaded."

    }

    if(failures.length > 0){
        setHealthOverviewMessage(
            `Some health data could not be loaded. ${failures.join(" · ")}`,
            "error"
        )
    }
    else{
        setHealthOverviewMessage("")
    }

}


function renderHealthConnection(connection){

    if(isGoogleHealthReauthorizationRequired(connection)){
        healthConnectionReady = false
        updateHealthAutoSyncAvailability()
        markGoogleHealthReauthorizationRequired()
        return
    }

    healthConnectionReady =
    Boolean(connection.connected)
    updateHealthAutoSyncAvailability()

    const title =
    document.getElementById(
        "healthConnectionTitle"
    )

    const description =
    document.getElementById(
        "healthConnectionDescription"
    )

    const connectButton =
    document.getElementById(
        "healthConnectButton"
    )

    const connectedBadge =
    document.getElementById(
        "healthConnectedBadge"
    )

    const syncButton =
    document.getElementById(
        "healthSyncButton"
    )

    const connectionCard =
    document.getElementById(
        "healthConnectionCard"
    )

    if(connection.connected){

        title.textContent =
        "Google Health connected"

        description.textContent =
        "Your latest synced health data is shown below."

        connectButton.hidden = true
        connectedBadge.hidden = false
        syncButton.disabled = false
        connectionCard.classList.add(
            "is-connected"
        )

        return

    }


    title.textContent =
    "Connect Google Health"

    description.textContent =
    "Connect your account to sync activity, sleep, and vitals."

    connectButton.hidden = false
    connectedBadge.hidden = true
    syncButton.disabled = true
    connectionCard.classList.remove(
        "is-connected"
    )

}


function renderHealthConnectionError(){

    healthConnectionReady = false
    updateHealthAutoSyncAvailability()

    document.getElementById(
        "healthConnectionTitle"
    ).textContent =
    "Google Health connection status unavailable"

    document.getElementById(
        "healthConnectionDescription"
    ).textContent =
    "Could not check the connection. Please retry."

    document.getElementById(
        "healthConnectButton"
    ).hidden = true

    document.getElementById(
        "healthConnectedBadge"
    ).hidden = true

    document.getElementById(
        "healthSyncButton"
    ).disabled = true

    document.getElementById(
        "healthConnectionCard"
    ).classList.remove(
        "is-connected"
    )

}


function renderHealthMetrics(
    activity,
    vitals,
    sleepSessions,
    sleepDate
){

    setHealthMetric(
        "healthStepsValue",
        activity && activity.steps,
        ""
    )

    setHealthMetric(
        "healthEnergyValue",
        activity && activity.active_energy_kcal,
        " kcal"
    )

    setHealthMetric(
        "healthHeartRateValue",
        vitals && vitals.resting_heart_rate_bpm,
        " bpm"
    )

    setHealthMetric(
        "healthHRVValue",
        vitals && vitals.hrv_ms,
        " ms"
    )

    const mainSleepSessions =
    sleepSessions.filter(
        session =>
        session.is_main_sleep &&
        !session.is_nap
    )

    if(mainSleepSessions.length === 0){

        setHealthMetric(
            "healthSleepValue",
            null,
            ""
        )
    }
    else{

        const asleepMinutes =
        mainSleepSessions.reduce(
            (total, session) => {
                const asleep =
                Number.isFinite(
                    session.minutes_asleep
                )
                    ? session.minutes_asleep
                    : session.duration_minutes

                return total + asleep
            },
            0
        )

        document.getElementById(
            "healthSleepValue"
        ).textContent =
        formatHealthDuration(asleepMinutes)

    }

    renderHealthSleepCard(
        sleepSessions,
        sleepDate
    )
    renderHealthVitals(vitals)

}


function setHealthMetric(
    elementId,
    value,
    suffix
){

    const element =
    document.getElementById(
        elementId
    )

    if(value === null || value === undefined){
        element.textContent = "—"
        return
    }

    const number =
    Number(value)

    if(!Number.isFinite(number)){
        element.textContent = "—"
        return
    }

    const roundUp =
    elementId === "healthEnergyValue" ||
    elementId === "healthHRVValue"

    const formatted =
    roundUp
        ? new Intl.NumberFormat().format(Math.ceil(number))
        : elementId === "healthStepsValue"
            ? new Intl.NumberFormat().format(number)
            : new Intl.NumberFormat(
                undefined,
                { maximumFractionDigits: 1 }
            ).format(number)

    element.textContent =
    formatted + suffix

}


function renderHealthSleepCard(
    sleepSessions,
    sleepDate
){

    const mainSleepSessions =
    sleepSessions.filter(
        session =>
        session.is_main_sleep &&
        !session.is_nap
    )

    const stagesBar =
    document.getElementById(
        "healthSleepStagesBar"
    )

    const stageLegend =
    document.getElementById(
        "healthSleepStageLegend"
    )

    const status =
    document.getElementById(
        "healthSleepStagesStatus"
    )

    const stageDefinitions = [
        {key: "DEEP", label: "Deep", className: "deep"},
        {key: "LIGHT", label: "Light", className: "light"},
        {key: "REM", label: "REM", className: "rem"},
        {key: "AWAKE", label: "Awake", className: "awake"}
    ]

    stagesBar.replaceChildren()
    stageLegend.replaceChildren()

    if(mainSleepSessions.length === 0){
        document.getElementById(
            "healthSleepCardDuration"
        ).textContent = "—"
        document.getElementById(
            "healthSleepBedtime"
        ).textContent = "—"
        document.getElementById(
            "healthSleepWakeTime"
        ).textContent = "—"
        status.textContent =
        `No sleep data is available for the night of ${formatHealthOverviewDate(sleepDate)}.`
        renderHealthSleepStageLegend(
            stageDefinitions,
            {},
            stageLegend
        )
        return
    }

    const asleepMinutes =
    mainSleepSessions.reduce(
        (total, session) => {
            const asleep = Number(session.minutes_asleep)
            const duration = Number(session.duration_minutes)
            return total + (
                Number.isFinite(asleep) && asleep > 0
                    ? asleep
                    : Number.isFinite(duration)
                        ? duration
                        : 0
            )
        },
        0
    )

    document.getElementById(
        "healthSleepCardDuration"
    ).textContent =
    formatHealthDuration(asleepMinutes)

    const totals = {
        DEEP: 0,
        LIGHT: 0,
        REM: 0,
        AWAKE: 0
    }

    mainSleepSessions.forEach(
        session => {
            if(!Array.isArray(session.stages)){
                return
            }

            session.stages.forEach(
                stage => {
                    const stageName =
                    String(stage.stage || "")
                    .toUpperCase()
                    .replace(/^SLEEP_STAGE_TYPE_/, "")

                    if(
                        Object.prototype.hasOwnProperty.call(
                            totals,
                            stageName
                        )
                    ){
                        const duration =
                        Number(stage.duration_minutes)

                        if(Number.isFinite(duration) && duration > 0){
                            totals[stageName] += duration
                        }
                    }
                }
            )
        }
    )

    const totalStageMinutes =
    Object.values(totals).reduce(
        (total, minutes) => total + minutes,
        0
    )

    if(totalStageMinutes === 0){
        status.textContent =
        "Sleep stage details are not available for this session."
    }
    else{
        status.textContent = ""
        stageDefinitions.forEach(
            stage => {
                const minutes = totals[stage.key]

                if(minutes <= 0){
                    return
                }

                const segment =
                document.createElement("span")

                segment.className =
                `health-sleep-stage-segment health-sleep-stage-${stage.className}`
                segment.style.width =
                `${minutes / totalStageMinutes * 100}%`
                segment.setAttribute("aria-hidden", "true")
                stagesBar.appendChild(segment)
            }
        )

        stagesBar.setAttribute(
            "aria-label",
            stageDefinitions
            .map(
                stage =>
                `${stage.label}: ${formatHealthDuration(totals[stage.key])}`
            )
            .join(", ")
        )
    }

    renderHealthSleepStageLegend(
        stageDefinitions,
        totals,
        stageLegend
    )

    const bedtime =
    mainSleepSessions
    .map(session => new Date(session.start_time))
    .filter(date => Number.isFinite(date.getTime()))
    .sort((left, right) => left - right)[0]

    const wakeTime =
    mainSleepSessions
    .map(session => new Date(session.end_time))
    .filter(date => Number.isFinite(date.getTime()))
    .sort((left, right) => right - left)[0]

    document.getElementById(
        "healthSleepBedtime"
    ).textContent =
    bedtime
        ? formatHealthClockTime(bedtime)
        : "—"

    document.getElementById(
        "healthSleepWakeTime"
    ).textContent =
    wakeTime
        ? formatHealthClockTime(wakeTime)
        : "—"

}


function renderHealthSleepStageLegend(
    stageDefinitions,
    totals,
    legend
){

    stageDefinitions.forEach(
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
            document.createElement("span")

            value.className = "health-sleep-stage-value"

            const minutes =
            Number(totals[stage.key]) || 0

            value.textContent =
            minutes > 0
                ? formatHealthDuration(minutes)
                : "—"

            item.append(dot, label, value)
            legend.appendChild(item)
        }
    )

}


function formatHealthClockTime(date){

    return new Intl.DateTimeFormat(
        undefined,
        {
            hour: "numeric",
            minute: "2-digit",
            timeZone: "Asia/Kolkata"
        }
    ).format(date)

}


function renderHealthVitals(vitals){

    setHealthVital(
        "healthVitalsHeartRate",
        vitals && vitals.resting_heart_rate_bpm,
        "bpm"
    )

    setHealthVital(
        "healthVitalsHRV",
        vitals && vitals.hrv_ms,
        "ms",
        true
    )

    setHealthVital(
        "healthVitalsZone1",
        vitals && vitals.heart_rate_zone_1_minutes,
        "min"
    )

    setHealthVital(
        "healthVitalsZone2",
        vitals && vitals.heart_rate_zone_2_minutes,
        "min"
    )

}


function setHealthVital(
    elementId,
    value,
    unit,
    roundUp = false
){

    const element =
    document.getElementById(elementId)

    element.replaceChildren()

    const number = Number(value)
    if(value === null || value === undefined || !Number.isFinite(number)){
        element.textContent = "—"
        return
    }

    const formatted =
    roundUp
        ? Math.ceil(number)
        : new Intl.NumberFormat(
            undefined,
            {maximumFractionDigits: 1}
        ).format(number)

    element.append(
        document.createTextNode(
            typeof formatted === "number"
                ? new Intl.NumberFormat().format(formatted)
                : formatted
        )
    )

    const suffix =
    document.createElement("small")
    suffix.textContent = unit
    element.append(" ", suffix)

}


function renderHealthActivityChart(
    activityHistory,
    previousActivityHistory,
    period,
    periodName
){

    const chart =
    document.getElementById(
        "healthStepsChart"
    )

    const status =
    document.getElementById(
        "healthStepsChartStatus"
    )

    const periodLabel =
    document.getElementById(
        "healthStepsPeriodLabel"
    )

    periodLabel.textContent =
    periodName === "week"
        ? `Daily steps · ${formatHealthChartDate(period.from)} – ${formatHealthChartDate(period.to)}`
        : `Last 30 days · ${formatHealthChartDate(period.from)} – ${formatHealthChartDate(period.to)}`

    chart.replaceChildren()

    const stepsByDate = new Map()
    activityHistory.forEach(
        item => {
            if(!item.date){
                return
            }

            const steps =
            item.steps === null || item.steps === undefined
                ? null
                : Number(item.steps)

            stepsByDate.set(
                item.date.slice(0, 10),
                Number.isFinite(steps) ? steps : null
            )
        }
    )

    const chartDays =
    getHealthDatesInRange(
        period.from,
        period.to
    )

    const values =
    chartDays.map(
        date => ({
            date,
            steps: stepsByDate.get(date) ?? null
        })
    )

    const currentSteps =
    values
    .map(item => item.steps)
    .filter(Number.isFinite)

    const previousSteps =
    previousActivityHistory
    .filter(
        item =>
        item.steps !== null &&
        item.steps !== undefined &&
        Number.isFinite(Number(item.steps))
    )
    .map(item => Number(item.steps))

    const currentAverage =
    currentSteps.length > 0
        ? currentSteps.reduce((total, steps) => total + steps, 0) /
            currentSteps.length
        : null

    document.getElementById(
        "healthActivityAverage"
    ).textContent =
    currentAverage === null
        ? "—"
        : new Intl.NumberFormat().format(
            Math.round(currentAverage)
        )

    renderHealthActivityComparison(
        currentAverage,
        previousSteps,
        periodName
    )

    if(currentSteps.length === 0){
        status.textContent =
        "No step history is available for this period yet."
        return
    }

    status.textContent = ""

    const svgNS =
    "http://www.w3.org/2000/svg"

    const chartWidth =
    Math.max(
        680,
        chartDays.length * 42
    )

    const chartHeight = 205
    const left = 54
    const right = 18
    const top = 16
    const bottom = 32
    const plotWidth =
    chartWidth - left - right
    const plotHeight =
    chartHeight - top - bottom

    const maxSteps =
    Math.max(
        ...values
        .map(item => item.steps || 0),
        1000
    )

    const tickStep =
    Math.max(
        1000,
        Math.ceil(maxSteps / 3 / 1000) * 1000
    )

    const axisMax =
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

    svg.setAttribute(
        "width",
        chartWidth
    )

    svg.setAttribute(
        "height",
        chartHeight
    )

    svg.setAttribute(
        "role",
        "img"
    )

    svg.setAttribute(
        "aria-label",
        `Daily step counts from ${period.from} to ${period.to}`
    )

    const title =
    document.createElementNS(
        svgNS,
        "title"
    )

    title.textContent =
    `Steps from ${period.from} to ${period.to}`

    svg.appendChild(title)

    const defs =
    document.createElementNS(
        svgNS,
        "defs"
    )

    const gradient =
    document.createElementNS(
        svgNS,
        "linearGradient"
    )

    gradient.setAttribute("id", "healthStepsAreaFill")
    gradient.setAttribute("x1", "0")
    gradient.setAttribute("x2", "0")
    gradient.setAttribute("y1", "0")
    gradient.setAttribute("y2", "1")

    const gradientTop =
    document.createElementNS(
        svgNS,
        "stop"
    )
    gradientTop.setAttribute("offset", "0%")
    gradientTop.setAttribute("stop-color", "#3b82f6")
    gradientTop.setAttribute("stop-opacity", ".22")

    const gradientBottom =
    document.createElementNS(
        svgNS,
        "stop"
    )
    gradientBottom.setAttribute("offset", "100%")
    gradientBottom.setAttribute("stop-color", "#3b82f6")
    gradientBottom.setAttribute("stop-opacity", "0")

    gradient.append(gradientTop, gradientBottom)
    defs.appendChild(gradient)
    svg.appendChild(defs)

    for(let tick = 0; tick <= 3; tick++){

        const y =
        top + plotHeight -
        (tick / 3 * plotHeight)

        const line =
        document.createElementNS(
            svgNS,
            "line"
        )

        line.setAttribute("x1", left)
        line.setAttribute("x2", chartWidth - right)
        line.setAttribute("y1", y)
        line.setAttribute("y2", y)
        line.setAttribute("class", "health-chart-gridline")
        svg.appendChild(line)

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
        new Intl.NumberFormat(
            undefined,
            { notation: "compact" }
        ).format(tick * tickStep)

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
            ((item.steps || 0) / axisMax * plotHeight)

            return {
                ...item,
                x,
                y,
                hasData: Number.isFinite(item.steps)
            }
        }
    )

    const segments = []
    let activeSegment = []
    points.forEach(
        point => {
            if(point.hasData){
                activeSegment.push(point)
                return
            }

            if(activeSegment.length > 0){
                segments.push(activeSegment)
                activeSegment = []
            }
        }
    )
    if(activeSegment.length > 0){
        segments.push(activeSegment)
    }

    const baseline = top + plotHeight
    segments.forEach(
        segment => {
            if(segment.length > 1){
                const areaPath =
                document.createElementNS(
                    svgNS,
                    "path"
                )

                const areaPoints =
                segment
                .map(
                    (point, index) =>
                    `${index === 0 ? "M" : "L"} ${point.x} ${point.y}`
                )
                .join(" ")

                areaPath.setAttribute(
                    "d",
                    `${areaPoints} L ${segment[segment.length - 1].x} ${baseline} L ${segment[0].x} ${baseline} Z`
                )
                areaPath.setAttribute("class", "health-chart-area")
                svg.appendChild(areaPath)
            }

            const linePath =
            document.createElementNS(
                svgNS,
                "path"
            )

            linePath.setAttribute(
                "d",
                segment
                .map(
                    (point, index) =>
                    `${index === 0 ? "M" : "L"} ${point.x} ${point.y}`
                )
                .join(" ")
            )
            linePath.setAttribute("class", "health-chart-line")
            svg.appendChild(linePath)
        }
    )

    values.forEach(
        (item, index) => {

            const point = points[index]

            if(point.hasData){
                const circle =
                document.createElementNS(
                    svgNS,
                    "circle"
                )

                circle.setAttribute("cx", point.x)
                circle.setAttribute("cy", point.y)
                circle.setAttribute("r", "3.5")
                circle.setAttribute("class", "health-chart-point")

                const pointTitle =
                document.createElementNS(
                    svgNS,
                    "title"
                )

                pointTitle.textContent =
                `${formatHealthChartDate(item.date)}: ${new Intl.NumberFormat().format(item.steps)} steps`

                circle.appendChild(pointTitle)
                svg.appendChild(circle)

            }

            const shouldLabel =
            periodName === "week" ||
            index === 0 ||
            index === values.length - 1 ||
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
                periodName === "week"
                    ? new Intl.DateTimeFormat(
                        undefined,
                        { weekday: "short", timeZone: "UTC" }
                    ).format(
                        new Date(`${item.date}T00:00:00Z`)
                    )
                    : formatHealthChartDate(item.date)

                svg.appendChild(label)

            }

        }
    )

    chart.appendChild(svg)

}


function renderHealthActivityComparison(
    currentAverage,
    previousSteps,
    periodName
){

    const comparison =
    document.getElementById(
        "healthActivityComparison"
    )

    comparison.classList.remove(
        "positive",
        "negative"
    )

    const label =
    periodName === "week"
        ? "last week"
        : "previous 30 days"

    if(
        currentAverage === null ||
        previousSteps.length === 0
    ){
        comparison.textContent =
        "No previous-period data"
        return
    }

    const previousAverage =
    previousSteps.reduce(
        (total, steps) => total + steps,
        0
    ) / previousSteps.length

    if(previousAverage <= 0){
        comparison.textContent =
        "No previous-period data"
        return
    }

    const change =
    (currentAverage - previousAverage) /
    previousAverage * 100

    const direction =
    change > 0
        ? "↑"
        : change < 0
            ? "↓"
            : "→"

    if(change > 0){
        comparison.classList.add("positive")
    }
    else if(change < 0){
        comparison.classList.add("negative")
    }

    comparison.textContent =
    `${direction} ${Math.abs(change).toFixed(1)}% vs ${label}`

}


function getHealthActivityRange(
    period,
    selectedDate
){

    if(period === "month"){
        return {
            from: addHealthDays(selectedDate, -29),
            to: selectedDate
        }
    }

    const weekday =
    new Date(`${selectedDate}T00:00:00Z`)
    .getUTCDay()

    const daysSinceMonday =
    (weekday + 6) % 7

    return {
        from: addHealthDays(selectedDate, -daysSinceMonday),
        to: selectedDate
    }

}


function getHealthPreviousActivityRange(
    period,
    periodName
){

    if(periodName === "week"){
        return {
            from: addHealthDays(period.from, -7),
            to: addHealthDays(period.to, -7)
        }
    }

    return {
        from: addHealthDays(period.from, -30),
        to: addHealthDays(period.from, -1)
    }

}


function getHealthTodayDate(){

    const parts =
    new Intl.DateTimeFormat(
        "en-US",
        {
            timeZone: "Asia/Kolkata",
            year: "numeric",
            month: "2-digit",
            day: "2-digit"
        }
    ).formatToParts(
        new Date()
    )

    const values = {}

    parts.forEach(
        part => {
            values[part.type] = part.value
        }
    )

    return `${values.year}-${values.month}-${values.day}`

}


function addHealthDays(
    date,
    days
){

    const result =
    new Date(
        `${date}T00:00:00Z`
    )

    result.setUTCDate(
        result.getUTCDate() + days
    )

    return result.toISOString().slice(0, 10)

}


function getHealthDatesInRange(
    from,
    to
){

    const dates = []

    for(let date = from; date <= to; date = addHealthDays(date, 1)){
        dates.push(date)
    }

    return dates

}


function formatHealthDuration(minutes){

    const totalMinutes =
    Math.max(
        0,
        Math.round(minutes)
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


function formatHealthChartDate(date){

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


function updateHealthPeriodButtons(){

    document
    .querySelectorAll(
        "[data-health-period]"
    )
    .forEach(button => {
        const active =
        button.dataset.healthPeriod ===
        healthOverviewPeriod

        button.classList.toggle(
            "active",
            active
        )

        button.setAttribute(
            "aria-pressed",
            String(active)
        )
    })

}


async function startHealthConnection(event){

    event.preventDefault()

    const button =
    document.getElementById(
        "healthConnectButton"
    )

    button.setAttribute(
        "aria-busy",
        "true"
    )

    setHealthOverviewMessage(
        "Starting Google Health connection..."
    )

    try{

        const result =
        await startGoogleHealthConnection()

        const authorizationURL =
        new URL(
            result.authorization_url
        )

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

        setHealthOverviewMessage(
            error.message ||
            "Could not start Google Health connection.",
            "error"
        )

    }

}


async function syncHealthOverview(){

    const button =
    document.getElementById(
        "healthSyncButton"
    )

    button.disabled = true
    button.textContent = "Syncing..."

    setHealthOverviewMessage(
        "Syncing activity, vitals, and last night's sleep..."
    )

    const syncOperations = [
        syncDailyActivity,
        syncDailyVitals,
        syncSleep
    ]

    const results = []
    for(const syncOperation of syncOperations){
        try{
            await syncOperation()
            results.push({status: "fulfilled"})
        }
        catch(reason){
            results.push({
                status: "rejected",
                reason
            })
        }
    }

    const failures =
    results
    .map(
        (result, index) => {
            const name = [
                "activity",
                "vitals",
                "sleep"
            ][index]

            return {
                result,
                name,
                message: result.status === "rejected" &&
                    result.reason instanceof Error
                    ? result.reason.message
                    : "request failed"
            }
        }
    )
    .filter(
        item =>
        item.result.status === "rejected"
    )

    await loadHealthOverview()

    if(
        failures.some(
            item =>
            item.result.status === "rejected" &&
            item.result.reason &&
            item.result.reason.reauthorizationRequired
        )
    ){
        markGoogleHealthReauthorizationRequired()
    }

    if(failures.length === 0){

        setHealthOverviewMessage(
            "Health data synced successfully.",
            "success"
        )

    }
    else{

        setHealthOverviewMessage(
            `Some data could not be synced: ${failures.map(item => `${item.name}: ${item.message}`).join(" · ")}`,
            "error"
        )

    }

    button.textContent = "↻ Sync health data"
    button.disabled =
    document.getElementById(
        "healthConnectedBadge"
    ).hidden

}


function setHealthOverviewMessage(
    message,
    type = ""
){

    const element =
    document.getElementById(
        "healthPageMessage"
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
