/**
 * Exemplos de uso das Custom Exceptions e Error Handler
 *
 * Este arquivo serve como documentação e referência
 */

import {
  NotFoundError,
  ValidationError,
  ApiError,
  UnauthorizedError,
  ForbiddenError,
} from "../errors";
import { handleError, withErrorHandling } from "../utils/errorHandler";


export const example1_BasicUsage = () => {
  throw new NotFoundError("Incident", "123");
};


export const example2_ErrorHandling = async () => {
  try {
    const incident = await fetchIncident("123");
    return incident;
  } catch (error) {
    handleError(error);
    throw error;
  }
};


export const example3_Validation = (email: string) => {
  if (!email.includes("@")) {
    throw new ValidationError("Email inválido", { field: "email" });
  }
};


export const example4_ApiError = async () => {
  try {
    const response = await fetch("/api/incidents/123");

    if (!response.ok) {
      const body = await response.json();
      throw ApiError.fromResponse(response, body);
    }

    return await response.json();
  } catch (error) {
    handleError(error);
    throw error;
  }
};


export const example5_Authentication = (token: string | null) => {
  if (!token) {
    throw new UnauthorizedError("Sessão expirada. Faça login novamente.");
  }
};


export const example6_Permissions = (userRole: string) => {
  if (userRole !== "admin") {
    throw new ForbiddenError(
      "Apenas administradores podem acessar este recurso."
    );
  }
};


export const example7_WithErrorHandling = withErrorHandling(async () => {
  const response = await fetch("/api/incidents");

  if (!response.ok) {
    throw ApiError.fromResponse(response);
  }

  return await response.json();
});


export const example8_MultipleErrors = async (incidentId: string) => {
  try {
    const incident = await fetchIncident(incidentId);

    if (!incident.title) {
      throw new ValidationError("Título é obrigatório", { field: "title" });
    }

    return incident;
  } catch (error) {
    handleError(error);
    throw error;
  }
};


export const example9_ReactComponent = `
import { useState } from "react";
import { NotFoundError, ValidationError } from "../errors";
import { handleError } from "../utils/errorHandler";

function IncidentForm() {
  const [incident, setIncident] = useState(null);
  const [error, setError] = useState(null);

  const fetchIncident = async (id: string) => {
    try {
      const response = await fetch(\`/api/incidents/\${id}\`);
      
      if (!response.ok) {
        throw new NotFoundError("Incident", id);
      }
      
      const data = await response.json();
      setIncident(data);
    } catch (error) {
      handleError(error);
      setError(error);
    }
  };

  const validateForm = (data: any) => {
    if (!data.title) {
      throw new ValidationError("Título é obrigatório", { field: "title" });
    }
    
    if (!data.description) {
      throw new ValidationError("Descrição é obrigatória", { field: "description" });
    }
  };

  return (
    <form onSubmit={handleSubmit}>
      {/* Form fields */}
    </form>
  );
}
`;


export const example10_ServiceLayer = `
import { NotFoundError, ApiError } from "../errors";
import { handleError } from "../utils/errorHandler";

export class IncidentService {
  async getIncidentById(id: string) {
    try {
      const response = await fetch(\`/api/incidents/\${id}\`);
      
      if (response.status === 404) {
        throw new NotFoundError("Incident", id);
      }
      
      if (!response.ok) {
        throw ApiError.fromResponse(response);
      }
      
      return await response.json();
    } catch (error) {
      handleError(error);
      throw error;
    }
  }
  
  async createIncident(data: any) {
    try {
      const response = await fetch("/api/incidents", {
        method: "POST",
        body: JSON.stringify(data),
      });
      
      if (!response.ok) {
        throw ApiError.fromResponse(response);
      }
      
      return await response.json();
    } catch (error) {
      handleError(error);
      throw error;
    }
  }
}
`;


async function fetchIncident(id: string) {
  return { id, title: "Test Incident" };
}
