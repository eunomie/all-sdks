(ns io.dagger.modules.myclojuremod.core
  (:import (io.dagger.client.modules.core Container Directory Workspace)))

(defrecord MyClojureMod [^Directory source ^String base-image-address])

(defn new-module
  {:dagger/constructor MyClojureMod}
  [^Workspace ws
   ^String ^{:dagger/default "alpine:3.24"} base-image-address]
  (->MyClojureMod (.directory ws "/") base-image-address))

(defn container
  "A container with the workspace source, ready to build."
  {:dagger/function MyClojureMod}
  ^Container [{:keys [source base-image-address]}]
  (-> (io.dagger.client.modules.core.Core/core)
      (.container)
      (.from base-image-address)
      (.withDirectory "/src" source)
      (.withWorkdir "/src")))

(defn sayHello
  {:dagger/function MyClojureMod}
  ^String [myClojureMod ^String name]
  (let [msg (-> (io.dagger.client.modules.greetings.Greetings/greetings)
                (.hello name))]
  (-> (container myClojureMod)
      (.withExec ["echo" msg])
      (.combinedOutput))))
