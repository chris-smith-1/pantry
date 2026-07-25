export type Meal = {
  id: number;
  name: string;
  createdAt: string;
  updatedAt: string;
};

const API_URL = import.meta.env.VITE_API_URL ?? "http://localhost:8080";

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(`${API_URL}${path}`, {
    headers: {
      "Content-Type": "application/json",
      ...(init?.headers ?? {}),
    },
    ...init,
  });

  if (!response.ok) {
    const body = await response.json().catch(() => ({}));
    const message =
      typeof body.error === "string" ? body.error : "Request failed";
    throw new Error(message);
  }

  return response.json() as Promise<T>;
}

export function getHealth() {
  return request<{ status: string }>("/health");
}

export function listMeals() {
  return request<Meal[]>("/api/meals");
}

export function createMeal(name: string) {
  return request<Meal>("/api/meals", {
    method: "POST",
    body: JSON.stringify({ name }),
  });
}
