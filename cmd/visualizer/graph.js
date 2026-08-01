let svg;
let graphRoot;

function initializeGraph() {

    const container = document.getElementById("hierarchy-container");

    svg = d3.select("#hierarchy-svg")
        .attr("width", container.clientWidth)
        .attr("height", container.clientHeight);

    svg.selectAll("*").remove();

    graphRoot = svg
        .append("g")
        .attr("id", "graphRoot");

    graphRoot.attr("transform", "translate(20,40)");

    console.log(
        "✓ D3 hierarchy initialized.",
        container.clientWidth,
        container.clientHeight
    );
}

function buildTree(payload) {

    const root = {

        name: payload.mission,

        type: "mission",

        children: []

    };

    const coordinator = payload.nodes.find(

        node => node.coordinator

    );

    if (!coordinator)
        return root;

    const coordinatorNode = {

        name: coordinator.domain,

        type: "domain",

        coordinator: true,

        children: []

    };

    root.children.push(
        coordinatorNode
    );

    payload.nodes.forEach(node => {

        if (!node.coordinator) {

            const domain = {

                name: node.domain,

                type: "domain",

                coordinator: false,

                children: []

            };

            node.agents.forEach(agent => {

                domain.children.push({

                    name: agent.name,

                    id: agent.id,

                    role: agent.role,

                    type: "agent"

                });

            });

            coordinatorNode.children.push(
                domain
            );

        } else {

            node.agents.forEach(agent => {

                coordinatorNode.children.push({

                    name: agent.name,

                    id: agent.id,

                    role: agent.role,

                    type: "agent"

                });

            });

        }

    });

    return root;

}

function buildTree(payload) {

    const coordinator =
        payload.nodes.find(n => n.coordinator);

    const root = {

        name: payload.mission,

        type: "mission",

        children: []

    };

    if (!coordinator)
        return root;

    const coordinatorNode = {

        name: coordinator.domain,

        type: "domain",

        coordinator: true,

        children: []

    };

    root.children.push(coordinatorNode);

    payload.nodes.forEach(node => {

        if (node.coordinator) {

            (node.agents || []).forEach(agent => {

                coordinatorNode.children.push({

                    name: agent.name,

                    id: agent.id,

                    role: agent.role,

                    type: "agent"

                });

            });

            return;
        }

        const domain = {

            name: node.domain,

            type: "domain",

            coordinator: false,

            children: []

        };

        node.agents.forEach(agent => {

            domain.children.push({

                name: agent.name,

                id: agent.id,

                role: agent.role,

                type: "agent"

            });

        });

        coordinatorNode.children.push(domain);

    });

    return root;

}

function updateHierarchyGraph(payload) {

    const tree = buildTree(payload);

    const root = d3.hierarchy(tree);

    const rect = svg.node().getBoundingClientRect();

const layout = d3.tree()
    .size([
        rect.height - 80,
        rect.width - 120
    ]);

    layout(root);
root.descendants().forEach(node => {
    console.log(
        node.data.name,
        "x =", node.x,
        "y =", node.y
    );
});


console.log("Nodes:", root.descendants().length);
console.log("Links:", root.links().length);
console.log(root.descendants());
    graphRoot.selectAll("*").remove();

    graphRoot
    .selectAll("line")
    .data(root.links())
    .enter()
    .append("line")
    .attr("x1", d => d.source.y + 60)
    .attr("y1", d => d.source.x)
    .attr("x2", d => d.target.y + 60)
    .attr("y2", d => d.target.x)
    .attr("stroke", "#888")
    .attr("stroke-width", 2);

    graphRoot
    .selectAll("circle")
    .data(root.descendants())
    .enter()
    .append("circle")
    .attr("cx", d => d.y + 60)
    .attr("cy", d => d.x)
    .attr("r", 10)
    .attr("fill", "steelblue");

    graphRoot
    .selectAll("text")
    .data(root.descendants())
    .enter()
    .append("text")
    .attr("x", d => d.y + 75)
    .attr("y", d => d.x + 5)
    .text(d => d.data.name)
    .style("font-size", "13px")
    .style("font-family", "Arial");

    console.log("ROOT");

    console.log(root);

}