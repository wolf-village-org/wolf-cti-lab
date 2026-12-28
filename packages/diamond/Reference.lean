import Diamond
import Lean.Data.Json

/- Run inside the paper's Lean project. This imports the published definitions.
   Event indices: reception, click, automated inspection, connection. -/
open Diamond Diamond.Inference
open Lean (Json toJson)
namespace LabReference

abbrev Occ := List (Fin 4)
def ids : Occ := [0,1,2,3]

def subsets : Occ → List Occ
  | [] => [[]]
  | i :: is => let t := subsets is; t ++ t.map (i :: ·)

def feasibleSets := (subsets ids).filter fun s =>
  s.all fun y => gates [] (ids.filter fun x => Diamond.Example.next x y) (fun x => has x s)

def observations := feasibleSets.filter fun s => has 0 s && has 3 s
set_option maxRecDepth 4000 in
example : feasibleSets.length = 8 ∧ observations = [[0,2,3],[0,1,3],[0,1,2,3]] := by decide

def evidence (state : Nat) (v : Bool) := state == 0 || (state == 1) == v
def question (q : Nat) (s : Occ) :=
  match q with
  | 0 => has 1 s
  | 1 => has 2 s
  | 2 => has 1 s || has 2 s
  | _ => has 1 s && has 2 s

def label : Verdict → String
  | .necessary => "necessary"
  | .refuted => "refuted"
  | .openQuestion => "openQuestion"
  | .inconsistent => "inconsistent"

def run (m a b q : Nat) : Json :=
  let base := if m == 0 then routes else observations
  let kept := base.filter fun s => evidence a (has 1 s) && evidence b (has 2 s)
  Json.mkObj [("mode",toJson m),("click",toJson a),("scan",toJson b),("q",toJson q),
    ("kept",toJson (kept.map (List.map Fin.val))),("verdict",toJson (label (judge kept (question q))))]

open Diamond.AG Diamond.AG.Examples in
def groupsTable : Json :=
  toJson ([initial,extended,rerun].map fun s =>
    (List.range 7).map fun i =>
      if s.ids.contains i then (assign s i).map toString |>.getD "-" else "absent")

def data : Json := Json.mkObj [
  ("runs", toJson ((List.range 2).flatMap fun m =>
    (List.range 3).flatMap fun a => (List.range 3).flatMap fun b =>
      (List.range 4).map fun q => run m a b q)),
  ("groups",groupsTable)]

end LabReference

def main : IO Unit := IO.println LabReference.data.compress
