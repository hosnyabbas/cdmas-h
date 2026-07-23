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



let hierarchy = {

    mission:"",
    domains:{}

};



ws.onopen=function(){

    status.innerHTML =
    "Connected to CDHMAS Event Gateway";

};



ws.onmessage=function(message){


    const event =
    JSON.parse(message.data);


    console.log(event);



    status.innerHTML =
    "Last Event: " + event.type;



    addEvent(event);



    processEvent(event);



    renderHierarchy();


};




function addEvent(event){


    const div =
    document.createElement("div");


    div.className="event";


    div.innerHTML =
    `
    <b>${event.type}</b>
    <br>
    Mission:
    ${event.mission_id}
    `;


    timeline.prepend(div);

}




function processEvent(event){



    switch(event.type){


        case "MissionCreated":

            hierarchy.mission =
            event.mission_id;

            break;



        case "DomainActivated":


            let domain =
            event.payload.domain;


            hierarchy.domains[domain]=
            {
                active:true,
                agents:[]
            };


            break;



        case "DomainDeactivated":

    const removed =
    event.payload.Domain;

    delete hierarchy.domains[removed];

    break;



        case "HierarchyCreated":

    hierarchy.mission = event.payload.mission;

    hierarchy.domains = {};

    event.payload.nodes.forEach(node => {

        hierarchy.domains[node.domain] = {
            active: true,
            coordinator: node.coordinator,
            agents: node.agents
        };

    });

    break;


    break;



    }


}




function renderHierarchy(){
console.log(hierarchy);

    let html="";


    html +=
    "<b>Mission:</b> "
    + hierarchy.mission
    +"<br><br>";



    for(
    let domain in hierarchy.domains
){


    let d = hierarchy.domains[domain];

html += `
<div class="domain">
    <h3>${d.coordinator ? "⭐ " : ""}${domain}</h3>
`;

d.agents.forEach(agent => {

    html += `
    <div class="agent">
        ${agent.id}<br>
        ${agent.name}<br>
        <small>${agent.role}</small>
    </div>
    `;

});

html += "</div>";

}



    if(
        Object.keys(hierarchy.domains).length===0
    ){

        html+="No active domains";

    }



    hierarchyView.innerHTML =
    html;


}





ws.onerror=function(){

    status.innerHTML =
    "WebSocket error";

};