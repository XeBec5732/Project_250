// Student result page

let exams = [];

async function loadResult() {
  try {
    const data = await api("/api/student/result");
    const s = data.student;
    exams = data.exams;

    document.getElementById("student-name").textContent = s.name;
    document.getElementById("profile").innerHTML = `
      <span>Student ID <b>${escapeHtml(s.student_id)}</b></span>
      <span>Class <b>${s.class}</b></span>
      <span>Section <b>${escapeHtml(s.section)}</b></span>
      <span>Roll <b>${s.roll}</b></span>`;

    // One button for each exam
    document.getElementById("exam-tabs").innerHTML = exams
      .map((e, i) => `<button data-index="${i}">${escapeHtml(e.exam)}</button>`).join("");
    document.querySelectorAll("#exam-tabs button").forEach(b =>
      b.addEventListener("click", () => showExam(Number(b.dataset.index))));

    if (exams.length) showExam(exams.length - 1); // show the latest exam first
  } catch (err) {
    location.href = "login.html"; // not logged in
  }
}

function showExam(index) {
  const exam = exams[index];
  document.querySelectorAll("#exam-tabs button").forEach((b, i) => b.classList.toggle("active", i === index));

  document.getElementById("exam-title").textContent = exam.exam;
  document.getElementById("total").textContent = exam.total;
  document.getElementById("gpa").textContent = exam.gpa.toFixed(2);
  document.getElementById("grade").textContent = exam.grade;
  const passed = exam.grade !== "F";
  const status = document.getElementById("status");
  status.textContent = passed ? "Passed" : "Failed";
  status.style.color = passed ? "#3d7a4f" : "var(--red)";

  document.getElementById("result-rows").innerHTML = exam.subjects.map(sub => `
    <tr>
      <td>${escapeHtml(sub.subject)}</td>
      <td>${sub.marks}</td>
      <td class="grade ${sub.grade === "F" ? "F" : ""}">${sub.grade}</td>
      <td>${sub.point.toFixed(2)}</td>
    </tr>`).join("");
}

document.querySelector(".logout").addEventListener("click", async () => {
  await api("/api/logout", "POST");
  location.href = "login.html";
});

loadResult();
