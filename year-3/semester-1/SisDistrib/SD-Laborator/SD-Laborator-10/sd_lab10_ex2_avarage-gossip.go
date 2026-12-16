package main

import (
	"bufio"
	"fmt"
	"math"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"sync"
)

/*
2. Implementați în Go algoritmul Average Gossip (cu schema Push-Pull) pentru un sistem dis-
tribuit cu n noduri (0, 1, . . . , n − 1) conectate conform unei topologii date, în care fiecare nod i
deține inițial o valoare reală xi (0).
Sistemul procesează o secvență de k iterații. La fiecare iterație, perechea de noduri vecine (muchia
(i, j)) care comunică se alege aleator. Cele două noduri comunică conform schemei Push-Pull.
După finalizarea celor k iterații, afișați dacă toate nodurile au ajuns la aceeași valoare și valoarea
în caz afirmativ. În caz negativ, afișați valorile tuturor nodurilor.
 5p
Formatul inputului:
• linia 1: n (numărul de noduri) și k (numărul de iterații);
• linia 2: n numere reale reprezentând valorile inițiale x0(0), x1(0), . . . , xn−1(0);
Formatul outputului:
• valorile finale x0(k), x1 (k), . . . , xn−1 (k) afișate cu 4 zecimale, separate prin spațiu;
Exemplu de input:
4 3
1.0 7.0 3.4 2.5
Exemplu de output:
3.2500 3.7000 3.7000 3.2500

*/

func citire(filename string) (n, k int, values []float64) {

	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Eroare la citirea fisierului de input")
	}

	scanner := bufio.NewScanner(file)

	scanner.Scan()
	text := scanner.Text()
	cuv := strings.Split(text, " ")

	n, err = strconv.Atoi(cuv[0])
	if err != nil {
		fmt.Println("Eroare la conversia lui n")
	}

	k, err = strconv.Atoi(cuv[1])
	if err != nil {
		fmt.Println("Eroare la conversia lui k")
	}

	scanner.Scan()
	text = scanner.Text()
	cuv = strings.Split(text, " ")

	values = make([]float64, n)

	for i := range n {
		var x float64
		x, err = strconv.ParseFloat(cuv[i], 64)
		if err != nil {
			fmt.Println("Eroare la conversia volorii x de pe poz:", i)
		}
		values[i] = x
	}

	if scanner.Err() != nil {
		fmt.Println("Eroare la scanner")
	}

	return n, k, values

}
func graphTopology(filename string) (edgs []Edge) {

	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Eroare la citirea fisierului de input")
	}

	scanner := bufio.NewScanner(file)

	scanner.Scan()
	text := scanner.Text()
	cuv := strings.Split(text, " ")

	var m int
	m, err = strconv.Atoi(cuv[0])
	if err != nil {
		fmt.Println("Eroare la conversia lui m")
	}

	edgs = make([]Edge, m)
	for i := range m {
		scanner.Scan()
		text = scanner.Text()
		cuv = strings.Split(text, " ")

		u, err := strconv.Atoi(cuv[0])
		if err != nil {
			fmt.Print("Eroarea la conversia nodului u din muchia de pe linia :", i)
		}
		v, err := strconv.Atoi(cuv[1])
		if err != nil {
			fmt.Print("Eroarea la conversia nodului v din muchia de pe linia :", i)
		}

		edgs[i] = Edge{u: u, v: v}

	}

	if scanner.Err() != nil {
		fmt.Println("Eroare la scanner")
	}

	return edgs

}

// muchie intre doua noduri, cu id-urile u si v
type Edge struct {
	u int
	v int
}

type Message struct {
	senderId    int
	destination int
	value       float64
	info        string
}

type Node struct {
	id    int
	value float64
	inbox chan Message
}

func (node *Node) push(destination int, nodes []Node, wg *sync.WaitGroup) {

	//trimitem nodului un mesaj PUSH cu valoarea curenta
	var push Message = Message{senderId: node.id, value: node.value, info: "PUSH"}
	nodes[destination].inbox <- push

	//asteptam raspunsul de tip PULL
	reply := <-node.inbox

	//actualizam valoarea
	node.value = (node.value + reply.value) / 2

	wg.Done()

}

func (node *Node) pull(msg Message, nodes []Node, wg *sync.WaitGroup) {

	//salvam copia inainte de actualizarea
	oldValue := node.value

	//actualizam valoarea
	node.value = (node.value + msg.value) / 2

	//trimitem nodului un mesaj PULL cu valorea veche
	var pull Message = Message{senderId: node.id, value: oldValue, info: "PULL"}
	nodes[msg.senderId].inbox <- pull

	wg.Done()
}

func (node *Node) run(nodes []Node, wg *sync.WaitGroup) {

	for msg := range node.inbox {
		switch msg.info {
		case "GOSSIP":
			node.push(msg.destination, nodes, wg)
		case "PUSH": //
			node.pull(msg, nodes, wg)
		}

	}
}

func makeNodes(n int, values []float64) (nodes []Node) {
	nodes = make([]Node, n)
	for i := range n {
		nodes[i] = Node{id: i, value: values[i], inbox: make(chan Message, n)}
	}
	return nodes
}

func consense(finalValues []float64) {

	var ok bool = true
	for i := 0; i < len(finalValues)-1 && ok == true; i++ {
		if math.Abs(finalValues[i]-finalValues[i+1]) > 1e-4 {
			ok = false
		}
	}

	if ok == true {
		fmt.Println(ok)
		fmt.Printf("%.4f\n", finalValues[0])
	} else {
		for i := range finalValues {
			fmt.Printf("%.4f ", finalValues[i])
		}
		fmt.Println()
	}
}

func AverageGossip(n, k int, values []float64) (finalValues []float64) {
	var nodes []Node = makeNodes(n, values)
	var edgs []Edge = graphTopology("muchii.txt")

	var wg sync.WaitGroup

	//pornim nodurile
	for i := range nodes {
		go nodes[i].run(nodes, &wg)
	}

	//incepem sa procesam cele k iteratii
	for range k {

		//alegem o muchie aleatore
		randEdge := edgs[rand.Intn(len(edgs))]

		wg.Add(2)

		p_i := randEdge.u
		p_j := randEdge.v

		//incepem gossipul dintre procesle p_i si p_j
		var gossip Message = Message{senderId: -1, destination: p_j, info: "GOSSIP"}
		nodes[p_i].inbox <- gossip

		wg.Wait()

	}

	//inchidem canalele
	for i := range nodes {
		close(nodes[i].inbox)
	}

	finalValues = make([]float64, n)
	for i := range nodes {
		finalValues[i] = nodes[i].value
	}

	return finalValues

}

func main() {
	n, k, values := citire("input2.txt")
	finalValues := AverageGossip(n, k, values)
	consense(finalValues)

}
