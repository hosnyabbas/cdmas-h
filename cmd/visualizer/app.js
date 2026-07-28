const ws =
new WebSocket(
    "ws://localhost:8080/events"
);

const timeline =
document.getElementById("timeline");

const status =
document.getElementById("status");

const hierarchyView =
document.getElementById("hierarchy");

const missionInfo =
document.getElementById("mission-info");
const filter =
document.getElementById("event-filter");

let selectedFilter = "All";

filter.onchange = function () {

    selectedFilter = filter.value;

    applyFilter();

};

let dashboard = {

    missionID: "",

    mission: "",

    status: "Waiting",

    phase: "None",

    coordinator: "",

    activeDomains: 0,

    activeAgents: 0,

    llmTime: "",

    domains: {},

    agents: {},

    hierarchy: null,

    timeline: [],

    lastEvent: null

};

ws.onopen = function () {

    status.innerHTML =
        "Connected to CDHMAS Event Gateway";

};

ws.onmessage = function (message) {

    const event =
        JSON.parse(message.data);

    console.log(
    JSON.stringify(event, null, 2)
);

    status.innerHTML =
        "Last Event: " + event.type;

    addEvent(event);

    processEvent(event);

    renderMissionInfo();

    renderHierarchy();

};

ws.onerror = function () {

    status.innerHTML =
        "WebSocket Error";

};

function addEvent(event) {

    dashboard.timeline.push(event);

    dashboard.lastEvent = event;

    renderTimeline();

}

function renderTimeline() {

    timeline.innerHTML = "";

    for (const event of [...dashboard.timeline].reverse()) {

        const div = document.createElement("div");

        div.className =
            "event " + getEventClass(event.type);

        const time =
            new Date(event.time).toLocaleTimeString();

        div.innerHTML = `
            <div class="event-header">
                <span class="event-time">${time}</span>
                <span class="event-icon">${getEventIcon(event.type)}</span>
                <span class="event-title">${getEventName(event.type)}</span>
            </div>

            <div class="event-body">
                Mission: ${event.mission_id}
            </div>
        `;

        timeline.appendChild(div);

    }

    applyFilter();

    timeline.scrollTop = 0;

}

function processEvent(event) {

    switch (event.type) {

        case "MissionCreated":

            dashboard.missionID =
                event.mission_id;

            dashboard.status =
                "Running";

            dashboard.phase =
                "Mission Created";

            break;

        case "HierarchyCreated":

            console.log(
        "HIERARCHY PAYLOAD:",
        JSON.stringify(event.payload,null,2)
    );
        dashboard.mission =
                event.payload.mission;

            dashboard.phase =
                "Hierarchy Created";

            dashboard.domains = {};

            dashboard.activeAgents = 0;

            dashboard.coordinator = "";

            event.payload.nodes.forEach(node => {

                dashboard.domains[node.domain] = {

                    coordinator: node.coordinator,

                    agents: node.agents

                };

                if (node.coordinator) {

                    dashboard.coordinator =
                        node.domain;

                }

                dashboard.activeAgents +=
                    node.agents.length;

            });

            dashboard.activeDomains =
                Object.keys(
                    dashboard.domains
                ).length;

            break;

        case "DomainDeactivated":

            // Temporary until backend JSON is standardized
            const removed =
                event.payload.domain ??
                event.payload.Domain;

            delete dashboard.domains[removed];

            dashboard.activeDomains =
                Object.keys(
                    dashboard.domains
                ).length;

            dashboard.activeAgents = 0;

            Object.values(
                dashboard.domains
            ).forEach(domain => {

                dashboard.activeAgents +=
                    domain.agents.length;

            });

            dashboard.phase =
                "Domain Deactivated";

            break;

        case "ReorganizationStarted":

            dashboard.phase =
                "Reorganization Started";

            break;

        case "ReorganizationCompleted":

            dashboard.phase =
                "Reorganization Completed";

            break;

    }

}

function renderMissionInfo() {

    missionInfo.innerHTML =
        `
        <b>Mission ID</b><br>
        ${dashboard.missionID}
        <br><br>

        <b>Mission</b><br>
        ${dashboard.mission}
        <br><br>

        <b>Status</b><br>
        ${dashboard.status}
        <br><br>

        <b>Current Phase</b><br>
        ${dashboard.phase}
        <br><br>

        <b>Coordinator</b><br>
        ${dashboard.coordinator}
        <br><br>

        <b>Active Domains</b><br>
        ${dashboard.activeDomains}
        <br><br>

        <b>Active Agents</b><br>
        ${dashboard.activeAgents}
        `;

}

function renderHierarchy() {

    let html = "";

    html += `
        <div class="mission-title">
            <b>Mission:</b>
            ${dashboard.mission}
        </div>
    `;


    html += `
        <div class="domains-container">
    `;


    for (let domain in dashboard.domains) {


        const d =
            dashboard.domains[domain];


        let domainClass =
            getDomainClass(domain);



        html +=
        `
        <div class="domain-card ${domainClass}
            ${d.coordinator ? "coordinator" : ""}">


            <div class="domain-header">

                ${d.coordinator ? "⭐ " : ""}

                ${getDomainIcon(domain)}
                ${domain}

            </div>


            ${
                d.coordinator
                ?
                `<div class="coordinator-label">
                    Coordinator Domain
                 </div>`
                :
                ""
            }


            <div class="agents">

        `;



        d.agents.forEach(agent => {


            html +=
            `
            <div class="agent-card">

                <b>${agent.id}</b>

                <br>

                ${agent.name}

                <br>

                <span>
                    ${agent.role}
                </span>

            </div>
            `;


        });



        html +=
        `
            </div>

        </div>
        `;


    }


    html +=
    `
        </div>
    `;



    if (
        Object.keys(
            dashboard.domains
        ).length === 0
    ){

        html +=
        `
        <div class="empty">
            No active domains
        </div>
        `;

    }


    hierarchyView.innerHTML =
        html;

}

function getDomainClass(domain){


    switch(domain){


        case "FireManagement":
            return "fire";


        case "MedicalManagement":
            return "medical";


        case "PoliceManagement":
            return "police";


        case "TrafficManagement":
            return "traffic";


        case "EvacuationManagement":
            return "evacuation";


        case "CommunicationManagement":
            return "communication";


        case "ResourceManagement":
            return "resource";


        default:
            return "";

    }

}

function getDomainIcon(domain){

    switch(domain){

        case "FireManagement":
            return "🔥";

        case "MedicalManagement":
            return "🏥";

        case "PoliceManagement":
            return "🚓";

        case "TrafficManagement":
            return "🚦";

        case "EvacuationManagement":
            return "🚑";

        case "CommunicationManagement":
            return "📡";

        case "ResourceManagement":
            return "📦";

        default:
            return "🌐";
    }

}
function getEventIcon(type) {

    switch(type){

        case "MissionCreated":
            return "🚀";

        case "MissionCompleted":
            return "🏁";

        case "OrganizationGenerated":
            return "🧠";

        case "HierarchyCreated":
            return "🌳";

        case "DomainActivated":
            return "🟢";

        case "DomainDeactivated":
            return "🔴";

        case "AgentAssigned":
            return "👤";

        case "AgentRemoved":
            return "➖";

        case "ReorganizationStarted":
            return "🔄";

        case "ReorganizationCompleted":
            return "✅";

        case "CoordinatorChanged":
            return "👑";

        case "PolicyApproved":
            return "✔️";

        case "PolicyRejected":
            return "❌";

        case "BlockchainApproved":
            return "⛓️";

        case "BlockchainRejected":
            return "🚫";

        default:
            return "📌";
    }
}

function getEventClass(type){

    switch(type){

        case "MissionCreated":
        case "MissionCompleted":
            return "mission";

        case "HierarchyCreated":
        case "DomainActivated":
        case "DomainDeactivated":
            return "hierarchy";

        case "ReorganizationStarted":
        case "ReorganizationCompleted":
            return "reorganization";

        case "PolicyApproved":
        case "PolicyRejected":
            return "policy";

        case "BlockchainApproved":
        case "BlockchainRejected":
            return "blockchain";

        default:
            return "";
    }
}

function matchesFilter(eventElement) {

    if (selectedFilter === "All")
        return true;

    return eventElement.classList.contains(
        selectedFilter.toLowerCase()
    );
}

function applyFilter() {

    document
        .querySelectorAll("#timeline .event")
        .forEach(event => {

            event.style.display =
                matchesFilter(event)
                ? ""
                : "none";

        });

}

function getEventName(type){

    switch(type){

        case "MissionCreated":
            return "Mission Created";

        case "HierarchyCreated":
            return "Hierarchy Created";

        case "ReorganizationStarted":
            return "Reorganization Started";

        case "ReorganizationCompleted":
            return "Reorganization Completed";

        case "DomainActivated":
            return "Domain Activated";

        case "DomainDeactivated":
            return "Domain Deactivated";

        default:
            return type;
    }

}