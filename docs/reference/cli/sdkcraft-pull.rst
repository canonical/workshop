.. _ref_sdkcraft_pull:


.. meta::
   :description: Reference documentation for the 'sdkcraft pull' command

sdkcraft pull
-------------

Download or retrieve artifacts defined for a part

.. rubric:: Usage

.. code-block:: console

   $ sdkcraft pull [--destructive-mode | --use-lxd] [--shell | --shell-after] [--debug] [--platform name | --build-for arch] [part-name ...]

.. rubric:: Description

Download or retrieve artifacts defined for a part. If part names
are specified only those parts will be pulled, otherwise all parts
will be pulled.

.. rubric:: Arguments

part-name (*)

   Optional list of parts to process


.. rubric:: Flags

--destructive-mode

   Build in the current host

--use-lxd

   Build in a LXD container.

--shell

   Shell into the environment in lieu of the step to run.

--shell-after

   Shell into the environment after the step has run.

--debug

   Shell into the environment if the build fails.

--platform name

   Set platform to build for

--build-for arch

   Set architecture to build for

