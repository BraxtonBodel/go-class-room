# Go Learning Room 🚀

> *"Theory First. Code Second. Deep Understanding Always."*

## 📖 About This Repository
This repository documents a journey into the depths of the **Go programming language**. It is not just a collection of solved problems, but a laboratory for understanding **algorithms, data structures, and idiomatic Go patterns**.

The goal is not to pass a test, but to master the *Why* and *How* of every byte we write.

## 🤖 AI-Assisted Pair Programming
This project is built using a **Human-AI Collaboration Model**.
I (Manifest) pair program with an advanced AI Agent (Antigravity). We follow strict protocols to ensure learning happens:

- **No Code Generation without Explanation**: The AI acts as a "Senior Mentor", forcing me to analyze logic before typing.
- **Socratic Method**: We discuss time/space complexity, edge cases, and memory management (Stack vs Heap) before implementation.
- **Mode-Based & Task-Bound**: We operate in strict "Modes" (e.g., `CODING_CHALLENGE_TEACHER`) to maintain focus.

## 🧠 Solved Challenges & Concepts

### 1. Palindrome Number
*   **Concept**: Mathematical Reversion vs String Conversion.
*   **Key Insight**: Using `Modulo % 10` and `Division / 10` helps us reverse integers in **O(1) Space**, avoiding heap allocation for strings.
*   **Edge Cases**: Negative numbers and multiples of 10.

### 2. Roman to Integer
*   **Concept**: Linear Scanning with Lookahead.
*   **Key Insight**: The simple rule *"If my neighbor is bigger, I subtract myself"* simplifies the logic, avoiding complex nested conditionals.
*   **Structure**: `map[byte]int` for O(1) lookups.

### 3. Longest Common Prefix
*   **Concept**: Vertical Scanning (Column-based) vs Horizontal Scanning (Row-based).
*   **Key Insight**: Visualizing an array of strings as a **2D Character Matrix**. We iterate column by column to detect mismatches early.
*   **Optimization**: Using slicing (`strs[0][:i]`) to return results without string concatenation.

## 🛠️ Tech Stack
*   **Language**: Go 1.25.6
*   **Testing**: Table-Driven Tests (`t.Run`, struct slices)
*   **Tooling**: Git, VS Code

---
*Created by Braxton Bonilla with Antigravity AI.*
