package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strconv"
	"time"
)

type SortRequest struct {
	Size      int    `json:"size"`
	Algorithm string `json:"algorithm"`
}

type SortStep struct {
	Array     []int `json:"array"`
	Comparing []int `json:"comparing"`
	Swapping  []int `json:"swapping"`
	Sorted    []int `json:"sorted"`
	Iteration int   `json:"iteration"`
}

func main() {
	http.HandleFunc("/", serveHTML)
	http.HandleFunc("/api/sort", handleSort)
	http.HandleFunc("/api/random", handleRandom)

	fmt.Println("Server started at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

func serveHTML(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, htmlTemplate)
}

func handleRandom(w http.ResponseWriter, r *http.Request) {
	sizeStr := r.URL.Query().Get("size")
	size, _ := strconv.Atoi(sizeStr)
	if size <= 0 || size > 100 {
		size = 30
	}

	rand.Seed(time.Now().UnixNano())
	arr := make([]int, size)
	for i := 0; i < size; i++ {
		arr[i] = rand.Intn(100) + 1
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"array": arr,
	})
}

func handleSort(w http.ResponseWriter, r *http.Request) {
	var req SortRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	rand.Seed(time.Now().UnixNano())
	array := make([]int, req.Size)
	for i := 0; i < req.Size; i++ {
		array[i] = rand.Intn(100) + 1
	}

	var steps []SortStep

	switch req.Algorithm {
	case "bubble":
		steps = bubbleSortSteps(array)
	case "selection":
		steps = selectionSortSteps(array)
	case "insertion":
		steps = insertionSortSteps(array)
	case "quick":
		steps = quickSortSteps(array)
	case "merge":
		steps = mergeSortSteps(array)
	case "heap":
		steps = heapSortSteps(array)
	default:
		steps = bubbleSortSteps(array)
	}

	response := map[string]interface{}{
		"steps":           steps,
		"totalIterations": len(steps),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// 1. Bubble Sort
func bubbleSortSteps(arr []int) []SortStep {
	steps := []SortStep{}
	array := make([]int, len(arr))
	copy(array, arr)
	n := len(array)
	iteration := 0

	steps = append(steps, SortStep{
		Array:     copySlice(array),
		Comparing: []int{},
		Swapping:  []int{},
		Sorted:    []int{},
		Iteration: iteration,
	})

	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			iteration++

			steps = append(steps, SortStep{
				Array:     copySlice(array),
				Comparing: []int{j, j + 1},
				Swapping:  []int{},
				Sorted:    getSortedRange(n, n-i),
				Iteration: iteration,
			})

			if array[j] > array[j+1] {
				array[j], array[j+1] = array[j+1], array[j]

				steps = append(steps, SortStep{
					Array:     copySlice(array),
					Comparing: []int{},
					Swapping:  []int{j, j + 1},
					Sorted:    getSortedRange(n, n-i),
					Iteration: iteration,
				})
			}
		}
	}

	steps = append(steps, SortStep{
		Array:     copySlice(array),
		Comparing: []int{},
		Swapping:  []int{},
		Sorted:    getAllIndices(n),
		Iteration: iteration,
	})

	return steps
}

// 2. Selection Sort
func selectionSortSteps(arr []int) []SortStep {
	steps := []SortStep{}
	array := make([]int, len(arr))
	copy(array, arr)
	n := len(array)
	iteration := 0

	steps = append(steps, SortStep{
		Array:     copySlice(array),
		Comparing: []int{},
		Swapping:  []int{},
		Sorted:    []int{},
		Iteration: iteration,
	})

	for i := 0; i < n-1; i++ {
		minIdx := i
		for j := i + 1; j < n; j++ {
			iteration++
			steps = append(steps, SortStep{
				Array:     copySlice(array),
				Comparing: []int{minIdx, j},
				Swapping:  []int{},
				Sorted:    getRange(0, i),
				Iteration: iteration,
			})

			if array[j] < array[minIdx] {
				minIdx = j
			}
		}

		if minIdx != i {
			array[i], array[minIdx] = array[minIdx], array[i]
			steps = append(steps, SortStep{
				Array:     copySlice(array),
				Comparing: []int{},
				Swapping:  []int{i, minIdx},
				Sorted:    getRange(0, i),
				Iteration: iteration,
			})
		}
	}

	steps = append(steps, SortStep{
		Array:     copySlice(array),
		Comparing: []int{},
		Swapping:  []int{},
		Sorted:    getAllIndices(n),
		Iteration: iteration,
	})

	return steps
}

// 3. Insertion Sort
func insertionSortSteps(arr []int) []SortStep {
	steps := []SortStep{}
	array := make([]int, len(arr))
	copy(array, arr)
	n := len(array)
	iteration := 0

	steps = append(steps, SortStep{
		Array:     copySlice(array),
		Comparing: []int{},
		Swapping:  []int{},
		Sorted:    []int{0},
		Iteration: iteration,
	})

	for i := 1; i < n; i++ {
		key := array[i]
		j := i - 1

		for j >= 0 && array[j] > key {
			iteration++
			array[j+1] = array[j]
			steps = append(steps, SortStep{
				Array:     copySlice(array),
				Comparing: []int{j, j + 1},
				Swapping:  []int{j, j + 1},
				Sorted:    getRange(0, i),
				Iteration: iteration,
			})
			j--
		}
		array[j+1] = key

		steps = append(steps, SortStep{
			Array:     copySlice(array),
			Comparing: []int{},
			Swapping:  []int{},
			Sorted:    getRange(0, i+1),
			Iteration: iteration,
		})
	}

	return steps
}

// 4. Quick Sort
func quickSortSteps(arr []int) []SortStep {
	steps := []SortStep{}
	array := make([]int, len(arr))
	copy(array, arr)
	iteration := 0

	var quickSort func([]int, int, int)
	quickSort = func(arr []int, low, high int) {
		if low < high {
			pi := partition(arr, low, high, &iteration, &steps, array)
			quickSort(arr, low, pi-1)
			quickSort(arr, pi+1, high)
		}
	}

	quickSort(array, 0, len(array)-1)

	steps = append(steps, SortStep{
		Array:     copySlice(array),
		Comparing: []int{},
		Swapping:  []int{},
		Sorted:    getAllIndices(len(array)),
		Iteration: iteration,
	})

	return steps
}

func partition(arr []int, low, high int, iteration *int, steps *[]SortStep, original []int) int {
	pivot := arr[high]
	i := low - 1

	for j := low; j < high; j++ {
		*iteration++
		*steps = append(*steps, SortStep{
			Array:     copySlice(original),
			Comparing: []int{j, high},
			Swapping:  []int{},
			Sorted:    []int{},
			Iteration: *iteration,
		})

		if arr[j] <= pivot {
			i++
			arr[i], arr[j] = arr[j], arr[i]
		}
	}
	arr[i+1], arr[high] = arr[high], arr[i+1]
	return i + 1
}

// 5. Merge Sort
func mergeSortSteps(arr []int) []SortStep {
	steps := []SortStep{}
	array := make([]int, len(arr))
	copy(array, arr)
	iteration := 0

	var mergeSort func([]int) []int
	mergeSort = func(arr []int) []int {
		if len(arr) <= 1 {
			return arr
		}
		mid := len(arr) / 2
		left := mergeSort(arr[:mid])
		right := mergeSort(arr[mid:])
		return merge(left, right, &iteration, &steps, array)
	}

	result := mergeSort(array)
	copy(array, result)

	steps = append(steps, SortStep{
		Array:     copySlice(array),
		Comparing: []int{},
		Swapping:  []int{},
		Sorted:    getAllIndices(len(array)),
		Iteration: iteration,
	})

	return steps
}

func merge(left, right []int, iteration *int, steps *[]SortStep, original []int) []int {
	result := make([]int, 0, len(left)+len(right))
	i, j := 0, 0

	for i < len(left) && j < len(right) {
		*iteration++
		*steps = append(*steps, SortStep{
			Array:     copySlice(original),
			Comparing: []int{i, j},
			Swapping:  []int{},
			Sorted:    []int{},
			Iteration: *iteration,
		})

		if left[i] <= right[j] {
			result = append(result, left[i])
			i++
		} else {
			result = append(result, right[j])
			j++
		}
	}

	result = append(result, left[i:]...)
	result = append(result, right[j:]...)
	return result
}

// 6. Heap Sort
func heapSortSteps(arr []int) []SortStep {
	steps := []SortStep{}
	array := make([]int, len(arr))
	copy(array, arr)
	n := len(array)
	iteration := 0

	for i := n/2 - 1; i >= 0; i-- {
		heapify(array, n, i, &iteration, &steps)
	}

	for i := n - 1; i > 0; i-- {
		array[0], array[i] = array[i], array[0]
		steps = append(steps, SortStep{
			Array:     copySlice(array),
			Comparing: []int{},
			Swapping:  []int{0, i},
			Sorted:    getRange(i, n),
			Iteration: iteration,
		})
		heapify(array, i, 0, &iteration, &steps)
	}

	steps = append(steps, SortStep{
		Array:     copySlice(array),
		Comparing: []int{},
		Swapping:  []int{},
		Sorted:    getAllIndices(n),
		Iteration: iteration,
	})

	return steps
}

func heapify(arr []int, n, i int, iteration *int, steps *[]SortStep) {
	largest := i
	left := 2*i + 1
	right := 2*i + 2

	if left < n && arr[left] > arr[largest] {
		largest = left
	}
	if right < n && arr[right] > arr[largest] {
		largest = right
	}
	*iteration++

	*steps = append(*steps, SortStep{
		Array:     copySlice(arr),
		Comparing: []int{i, left, right},
		Swapping:  []int{},
		Sorted:    []int{},
		Iteration: *iteration,
	})

	if largest != i {
		arr[i], arr[largest] = arr[largest], arr[i]
		*steps = append(*steps, SortStep{
			Array:     copySlice(arr),
			Comparing: []int{},
			Swapping:  []int{i, largest},
			Sorted:    []int{},
			Iteration: *iteration,
		})
		heapify(arr, n, largest, iteration, steps)
	}
}

// Helper functions
func copySlice(src []int) []int {
	dst := make([]int, len(src))
	copy(dst, src)
	return dst
}

func getSortedRange(n, startIdx int) []int {
	sorted := []int{}
	for i := startIdx; i < n; i++ {
		sorted = append(sorted, i)
	}
	return sorted
}

func getRange(start, end int) []int {
	indices := []int{}
	for i := start; i < end; i++ {
		indices = append(indices, i)
	}
	return indices
}

func getAllIndices(n int) []int {
	indices := make([]int, n)
	for i := 0; i < n; i++ {
		indices[i] = i
	}
	return indices
}

const htmlTemplate = `<!DOCTYPE html>
<html lang="ru">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Sorting Algorithm Visualizer</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            padding: 20px;
        }
        
        .container {
            max-width: 1400px;
            margin: 0 auto;
            background: white;
            border-radius: 20px;
            box-shadow: 0 20px 60px rgba(0,0,0,0.3);
            overflow: hidden;
        }
        
        .header {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            padding: 30px;
            text-align: center;
        }
        
        .header h1 {
            font-size: 2.5em;
            margin-bottom: 10px;
        }
        
        .controls {
            padding: 20px 30px;
            background: #f8f9fa;
            border-bottom: 1px solid #e0e0e0;
            display: flex;
            gap: 20px;
            flex-wrap: wrap;
            align-items: flex-end;
        }
        
        .control-group {
            display: flex;
            flex-direction: column;
            gap: 8px;
        }
        
        .control-group label {
            font-weight: 600;
            color: #333;
            font-size: 0.9em;
        }
        
        select, input, button {
            padding: 10px 15px;
            border: 2px solid #e0e0e0;
            border-radius: 8px;
            font-size: 14px;
            transition: all 0.3s;
        }
        
        select:focus, input:focus {
            outline: none;
            border-color: #667eea;
        }
        
        button {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            border: none;
            cursor: pointer;
            font-weight: 600;
            padding: 10px 25px;
        }
        
        button:hover {
            transform: translateY(-2px);
            box-shadow: 0 5px 15px rgba(102, 126, 234, 0.4);
        }
        
        .viz-container {
            padding: 30px;
            background: white;
        }
        
        .canvas-wrapper {
            background: #f8f9fa;
            border-radius: 10px;
            padding: 20px;
            overflow-x: auto;
        }
        
        canvas {
            display: block;
            margin: 0 auto;
            background: white;
            border-radius: 8px;
            box-shadow: 0 2px 8px rgba(0,0,0,0.1);
        }
        
        .info {
            padding: 20px 30px;
            background: #f8f9fa;
            border-top: 1px solid #e0e0e0;
            display: flex;
            justify-content: space-between;
            align-items: center;
            flex-wrap: wrap;
            gap: 15px;
        }
        
        .stats {
            display: flex;
            gap: 30px;
        }
        
        .stat {
            text-align: center;
        }
        
        .stat-label {
            font-size: 0.85em;
            color: #666;
            text-transform: uppercase;
            letter-spacing: 1px;
        }
        
        .stat-value {
            font-size: 1.8em;
            font-weight: bold;
            color: #667eea;
        }
        
        .algorithm-badge {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            padding: 8px 20px;
            border-radius: 20px;
            font-weight: 600;
        }
        
        .progress-bar {
            width: 100%;
            height: 4px;
            background: #e0e0e0;
            border-radius: 2px;
            overflow: hidden;
            margin-top: 10px;
        }
        
        .progress-fill {
            height: 100%;
            background: linear-gradient(90deg, #667eea, #764ba2);
            width: 0%;
            transition: width 0.3s;
        }
    </style>
</head>
<body>
<div class="container">
    <div class="header">
        <h1>🎨 Sorting Algorithm Visualizer</h1>
        <p>6 sorting algorithms in action</p>
    </div>
    
    <div class="controls">
        <div class="control-group">
            <label>📊 Algorithm</label>
            <select id="algorithm">
                <option value="bubble">🫧 Bubble Sort (Пузырьком)</option>
                <option value="selection">✅ Selection Sort (Выбором)</option>
                <option value="insertion">📌 Insertion Sort (Вставками)</option>
                <option value="quick">⚡ Quick Sort (Быстрая)</option>
                <option value="merge">🔄 Merge Sort (Слиянием)</option>
                <option value="heap">🌲 Heap Sort (Пирамидальная)</option>
            </select>
        </div>
        
        <div class="control-group">
            <label>🔢 Array Size</label>
            <input type="number" id="size" min="5" max="50" value="20">
        </div>
        
        <div class="control-group">
            <label>⏱️ Speed (ms)</label>
            <input type="range" id="speed" min="10" max="200" value="50">
            <span id="speedValue" style="font-size: 12px; text-align: center;">50ms</span>
        </div>
        
        <div class="control-group">
            <button id="startBtn">▶️ Start</button>
            <button id="randomBtn">🎲 Random Array</button>
        </div>
    </div>
    
    <div class="viz-container">
        <div class="canvas-wrapper">
            <canvas id="sortCanvas"></canvas>
        </div>
        <div class="progress-bar">
            <div class="progress-fill" id="progressFill"></div>
        </div>
    </div>
    
    <div class="info">
        <div class="algorithm-badge" id="algoName">Bubble Sort</div>
        <div class="stats">
            <div class="stat">
                <div class="stat-label">Iterations</div>
                <div class="stat-value" id="iterCount">0</div>
            </div>
            <div class="stat">
                <div class="stat-label">Progress</div>
                <div class="stat-value" id="progress">0%</div>
            </div>
        </div>
    </div>
</div>

<script>
    const canvas = document.getElementById('sortCanvas');
    const ctx = canvas.getContext('2d');
    
    let steps = [];
    let currentStep = 0;
    let animationInterval = null;
    let isAnimating = false;
    
    const algorithmSelect = document.getElementById('algorithm');
    const sizeInput = document.getElementById('size');
    const speedInput = document.getElementById('speed');
    const speedValue = document.getElementById('speedValue');
    const startBtn = document.getElementById('startBtn');
    const randomBtn = document.getElementById('randomBtn');
    const iterCountSpan = document.getElementById('iterCount');
    const progressSpan = document.getElementById('progress');
    const progressFill = document.getElementById('progressFill');
    const algoNameSpan = document.getElementById('algoName');
    
    speedInput.addEventListener('input', (e) => {
        speedValue.textContent = e.target.value + 'ms';
    });
    
    startBtn.addEventListener('click', startVisualization);
    randomBtn.addEventListener('click', generateRandomArray);
    
    async function startVisualization() {
        if (isAnimating) {
            if (animationInterval) {
                clearTimeout(animationInterval);
                animationInterval = null;
            }
            isAnimating = false;
            startBtn.textContent = '▶️ Start';
            return;
        }
        
        const algorithm = algorithmSelect.value;
        const size = parseInt(sizeInput.value);
        
        if (size < 5 || size > 50) {
            alert('Array size must be between 5 and 50');
            return;
        }
        
        startBtn.textContent = '⏸️ Pause';
        isAnimating = true;
        
        try {
            const response = await fetch('/api/sort', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ size: size, algorithm: algorithm })
            });
            
            if (!response.ok) {
                throw new Error('Server error: ' + response.status);
            }
            
            const data = await response.json();
            steps = data.steps;
            currentStep = 0;
            
            algoNameSpan.textContent = algorithmSelect.options[algorithmSelect.selectedIndex].text;
            iterCountSpan.textContent = data.totalIterations;
            
            animate();
        } catch (error) {
            console.error('Error:', error);
            alert('Sorting error: ' + error.message);
            stopAnimation();
            startBtn.textContent = '▶️ Start';
        }
    }
    
    function animate() {
        if (!isAnimating || currentStep >= steps.length) {
            if (currentStep >= steps.length) {
                stopAnimation();
                startBtn.textContent = '▶️ Start';
                algoNameSpan.textContent += " ✅ Done";
            }
            return;
        }
        
        drawCanvas(steps[currentStep]);
        
        const progress = ((currentStep + 1) / steps.length) * 100;
        progressSpan.textContent = Math.round(progress) + '%';
        progressFill.style.width = progress + '%';
        
        currentStep++;
        
        const speed = parseInt(speedInput.value);
        animationInterval = setTimeout(animate, speed);
    }
    
    function stopAnimation() {
        if (animationInterval) {
            clearTimeout(animationInterval);
            animationInterval = null;
        }
        isAnimating = false;
    }
    
    function drawCanvas(step) {
        if (!step || !step.Array) return;
        
        const array = step.Array;
        const comparing = step.Comparing || [];
        const swapping = step.Swapping || [];
        const sorted = step.Sorted || [];
        
        const container = canvas.parentElement;
        const width = Math.min(1200, container.clientWidth - 40);
        const height = 400;
        canvas.width = width;
        canvas.height = height;
        
        const barWidth = Math.max(3, (width / array.length) - 2);
        const maxValue = Math.max(...array, 1);
        
        ctx.clearRect(0, 0, width, height);
        
        for (let i = 0; i < array.length; i++) {
            const barHeight = (array[i] / maxValue) * (height - 60);
            const x = i * (barWidth + 2) + 5;
            const y = height - barHeight - 20;
            
            let color = '#3498db';
            
            if (sorted.includes(i)) {
                color = '#2ecc71';
            }
            if (swapping.includes(i)) {
                color = '#e74c3c';
            }
            if (comparing.includes(i)) {
                color = '#f39c12';
            }
            
            ctx.fillStyle = color;
            ctx.fillRect(x, y, barWidth, barHeight);
            
            ctx.fillStyle = '#333';
            ctx.font = '11px Arial';
            ctx.textAlign = 'center';
            ctx.fillText(array[i], x + barWidth / 2, y - 5);
        }
        
        ctx.fillStyle = '#667eea';
        ctx.font = 'bold 14px Arial';
        ctx.textAlign = 'center';
        ctx.fillText('Step ' + (step.Iteration + 1), width / 2, 25);
    }
    
    async function generateRandomArray() {
        if (isAnimating) {
            stopAnimation();
            startBtn.textContent = '▶️ Start';
        }
        
        const size = parseInt(sizeInput.value);
        
        try {
            const response = await fetch('/api/random?size=' + size);
            const data = await response.json();
            
            steps = [{
                Array: data.array,
                Comparing: [],
                Swapping: [],
                Sorted: [],
                Iteration: 0
            }];
            currentStep = 0;
            drawCanvas(steps[0]);
            iterCountSpan.textContent = '0';
            progressSpan.textContent = '0%';
            progressFill.style.width = '0%';
            algoNameSpan.textContent = algorithmSelect.options[algorithmSelect.selectedIndex].text;
        } catch (error) {
            console.error('Error:', error);
        }
    }
    
    generateRandomArray();
    
    window.addEventListener('resize', () => {
        if (steps.length > 0) {
            drawCanvas(steps[currentStep] || steps[0]);
        }
    });
</script>
</body>
</html>`
