#!/usr/bin/env python3
"""Verifica relatório semântico parcial da etapa 07, sem executar o programa."""
import json, os, pathlib, subprocess, sys
root=pathlib.Path(__file__).resolve().parent.parent
b=pathlib.Path(sys.argv[1]).resolve() if len(sys.argv)>1 else root/('tata.exe' if os.name=='nt' else 'tata')
args=[str(b),'inspecionar',str(root/'exemplos/detalhamento.tata'),'--fase','semantica','--formato','json']
a=subprocess.check_output(args); assert a==subprocess.check_output(args)
j=json.loads(a); r=j['regiões_detalhamento']
assert len(r)==3 and r[0]['política_efetiva']['tipos.inteiro']['valor']=='inteiro64'
assert r[1]['política_efetiva']['tipos.inteiro']['valor']=='inteiro8'
assert r[2]['política_efetiva']['tipos.inteiro']['reset'] and j['semântica_completa'] is False
assert [v['tipo'] for v in j['vínculos']]==['I64','I8','I32']
print('OK: inspeção parcial determinística, três regiões, reset e tipos.')
