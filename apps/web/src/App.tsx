import { useEffect, useState } from "react";
import type { FormEvent } from "react";
import { createMeal, getHealth, listMeals, type Meal } from "./api/client";
import "./App.css";

export default function App() {
  const [meals, setMeals] = useState<Meal[]>([]);
  const [name, setName] = useState("");
  const [status, setStatus] = useState<"loading" | "ready" | "error">(
    "loading",
  );
  const [error, setError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  async function loadMeals() {
    setStatus("loading");
    setError(null);

    try {
      await getHealth();
      const data = await listMeals();
      setMeals(data);
      setStatus("ready");
    } catch (err) {
      setStatus("error");
      setError(err instanceof Error ? err.message : "Something went wrong");
    }
  }

  useEffect(() => {
    void loadMeals();
  }, []);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const trimmed = name.trim();
    if (!trimmed) {
      return;
    }

    setSubmitting(true);
    setError(null);

    try {
      const meal = await createMeal(trimmed);
      setMeals((current) =>
        [...current, meal].sort((a, b) => a.name.localeCompare(b.name)),
      );
      setName("");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to add meal");
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <main className="app">
      <header className="hero">
        <p className="eyebrow">Pantry</p>
        <h1>Plan meals, build grocery lists</h1>
        <p className="subtitle">
          Monorepo boilerplate with React, Go, and MySQL.
        </p>
      </header>

      {status === "loading" && <p className="message">Connecting to API...</p>}

      {error && (
        <div className="banner error" role="alert">
          <p>{error}</p>
          <button type="button" onClick={() => void loadMeals()}>
            Retry
          </button>
        </div>
      )}

      {status === "ready" && (
        <section className="panel">
          <div className="panel-header">
            <h2>Saved meals</h2>
            <span>{meals.length} total</span>
          </div>

          <form className="meal-form" onSubmit={handleSubmit}>
            <label htmlFor="meal-name">Add a meal</label>
            <div className="meal-form-row">
              <input
                id="meal-name"
                value={name}
                onChange={(event) => setName(event.target.value)}
                placeholder="e.g. Taco night"
                disabled={submitting}
              />
              <button type="submit" disabled={submitting || !name.trim()}>
                {submitting ? "Saving..." : "Add meal"}
              </button>
            </div>
          </form>

          <ul className="meal-list">
            {meals.map((meal) => (
              <li key={meal.id}>{meal.name}</li>
            ))}
          </ul>
        </section>
      )}
    </main>
  );
}
