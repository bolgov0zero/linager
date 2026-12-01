#!/usr/bin/env python3
"""The icons are made from the one file of both applications: run docs/design/icons/gen.py."""
import os, runpy
runpy.run_path(os.path.join(os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))), "docs/design/icons/gen.py"))
