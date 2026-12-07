"""Calcula los indicadores de seguimiento a la fecha de corte.

Uso: python3 indicadores.py   (lee tareas.csv y los archivos mediciones-*.json de esta carpeta)
Las tarifas por hora son las de la Tarea 2 (Anexo C, supuesto S8).
"""
import csv
import json
from datetime import date
from pathlib import Path

AQUI = Path(__file__).resolve().parent
CORTE = date(2026, 12, 6)
TARIFA = {"Directora": 11000, "Analista": 9000, "Desarrollo": 8000, "QA": 8000}

tareas = list(csv.DictReader(open(AQUI / "tareas.csv", encoding="utf-8")))
for t in tareas:
    t["hp"] = float(t["horas_plan"])
    t["hr"] = float(t["horas_real"] or 0)
    t["tarifa"] = TARIFA[t["rol"]]
    t["plan"] = date.fromisoformat(t["fecha_plan"])
    t["real"] = date.fromisoformat(t["fecha_real"]) if t["fecha_real"] else None
    t["hecha"] = t["estado_corte"] == "Terminada" and t["real"] <= CORTE

total = len(tareas)
hechas = [t for t in tareas if t["hecha"]]
r = {"fecha_corte": CORTE.isoformat()}

# I1 Avance físico
r["I1_avance_fisico"] = {"terminadas": len(hechas), "total": total, "valor": round(100 * len(hechas) / total, 1)}
planificadas_al_corte = [t for t in tareas if t["plan"] <= CORTE]
r["I1_cumplimiento_actividades"] = {
    "terminadas_de_las_planificadas_al_corte": sum(1 for t in planificadas_al_corte if t["hecha"]),
    "planificadas_al_corte": len(planificadas_al_corte),
}
a_tiempo = [t for t in hechas if t["real"] <= t["plan"]]
r["I1_a_tiempo"] = {"a_tiempo": len(a_tiempo), "terminadas": len(hechas),
                    "valor": round(100 * len(a_tiempo) / len(hechas), 1),
                    "atrasadas": [t["id"] for t in hechas if t["real"] > t["plan"]]}

# I2 Valor ganado (costo = horas x tarifa)
bac = sum(t["hp"] * t["tarifa"] for t in tareas)
pv = sum(t["hp"] * t["tarifa"] for t in planificadas_al_corte)
ev = sum(t["hp"] * t["tarifa"] for t in hechas)
ac = sum(t["hr"] * t["tarifa"] for t in hechas)
cpi = ev / ac
r["I2_valor_ganado"] = {
    "BAC": bac, "PV": pv, "EV": ev, "AC": ac,
    "SV": ev - pv, "CV": ev - ac,
    "SPI": round(ev / pv, 2), "CPI": round(cpi, 2),
    "EAC": round(bac / cpi), "horas_plan_total": sum(t["hp"] for t in tareas),
    "horas_reales_terminadas": sum(t["hr"] for t in hechas),
}
for fase in ("Proyecto 1", "Cierre"):
    hf = [t for t in hechas if t["fase"] == fase]
    evf = sum(t["hp"] * t["tarifa"] for t in hf)
    acf = sum(t["hr"] * t["tarifa"] for t in hf)
    r["I2_valor_ganado"][f"CPI_{fase}"] = round(evf / acf, 2)

# I3 Cumplimiento de criterios de aceptación (historias comprometidas)
criterios = {"v1.0.0": {"cumplidos": 10, "comprometidos": 10, "del_backlog": 12},
             "v1.1.0": {"cumplidos": 16, "comprometidos": 16, "del_backlog": 16}}
for v in criterios.values():
    v["valor"] = round(100 * v["cumplidos"] / v["comprometidos"], 1)
    v["sobre_backlog"] = round(100 * v["cumplidos"] / v["del_backlog"], 1)
r["I3_criterios_aceptacion"] = criterios
# Requisitos de la fase 1 de la Tarea 2 (20 requisitos; RNF07 no aplica al producto)
req = {"cumple": 8, "parcial": 4, "no_cubierto": 7, "no_aplica": 1}
aplicables = req["cumple"] + req["parcial"] + req["no_cubierto"]
req["cobertura"] = round(100 * (req["cumple"] + 0.5 * req["parcial"]) / aplicables, 1)
r["I3_requisitos_tarea2"] = req

# I4 Resultados de pruebas
pruebas = {"v1.0.0": {"backend": 41, "frontend": 50, "e2e": 12, "aprobadas": 103},
           "v1.1.0": {"backend": 51, "frontend": 59, "e2e": 15, "aprobadas": 125}}
for v in pruebas.values():
    v["total"] = v["backend"] + v["frontend"] + v["e2e"]
    v["valor"] = round(100 * v["aprobadas"] / v["total"], 1)
r["I4_pruebas"] = pruebas

# I5 Defectos y retrabajo
retrabajo = sum(float(t["retrabajo_h"]) for t in hechas)
horas_reales = sum(t["hr"] for t in hechas)
r["I5_defectos"] = {"encontrados": 8, "cerrados": 8, "antes_de_publicar": 8,
                    "por_origen": {"revisión de código": 1, "pruebas unitarias": 1, "punta a punta": 2,
                                   "Lighthouse": 3, "revisión del historial": 1},
                    "retrabajo_h": retrabajo, "horas_reales": horas_reales,
                    "retrabajo_pct": round(100 * retrabajo / horas_reales, 1),
                    "pr_de_correccion": 5, "pr_totales_v1_0": 13}

# I6 Accesibilidad y rendimiento (Lighthouse y axe-core en 4 pantallas)
for v in ("v1.0.0", "v1.1.0"):
    m = json.load(open(AQUI / f"mediciones-{v}.json", encoding="utf-8"))
    lh = m["lighthouse"]
    r.setdefault("I6_lighthouse", {})[v] = {
        "accesibilidad_min": min(x["accesibilidad"] for x in lh.values()),
        "rendimiento_min": min(x["rendimiento"] for x in lh.values()),
        "cls_max": max(x["cls"] for x in lh.values()),
        "infracciones_axe": sum(x["infracciones"] for x in m["axe"].values()),
        "pantallas": len(lh),
        "intentos_bloqueados": f'{m["seguridad"]["fuerza_bruta_bloqueados"]} de 10 (intentos 6 a 15)',
    }

salida = json.dumps(r, indent=2, ensure_ascii=False)
(AQUI / "indicadores-resultado.json").write_text(salida, encoding="utf-8")
print(salida)
